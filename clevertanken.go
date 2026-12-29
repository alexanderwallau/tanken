package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const baseURL = "https://www.clever-tanken.de"

type station struct {
	ID, Name, Street, City, Distance, Changed string
	Price                                     float64
	History                                   []point
}

type point struct {
	Time  time.Time `json:"time"`
	Price float64   `json:"price"`
}

type client struct {
	http    *http.Client
	listURL string // Referer for the graph API
}

func newClient() *client {
	jar, _ := cookiejar.New(nil) // never fails with nil options
	return &client{http: &http.Client{Jar: jar, Timeout: 20 * time.Second}}
}

func (c *client) do(method, u string, header map[string]string) ([]byte, error) {
	req, err := http.NewRequest(method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "tanken-cli/"+version())
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("clever-tanken.de answered %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// stations returns the open stations around cfg.Location, cheapest first.
func (c *client) stations(cfg config) ([]station, error) {
	c.listURL = baseURL + "/tankstelle_liste?" + url.Values{
		"ort":        {cfg.Location},
		"spritsorte": {strconv.Itoa(fuelByKey(cfg.Fuel).id)},
		"r":          {strconv.Itoa(cfg.Radius)},
		"sort":       {"p"},
	}.Encode()
	body, err := c.do(http.MethodGet, c.listURL, nil)
	if err != nil {
		return nil, err
	}
	return parseStations(string(body))
}

// history returns the price changes of one station. The endpoint is the one
// behind the graph on the website; like the website, we have to send back the
// CSRF cookie that came with the station list.
func (c *client) history(id string, fuelID int, from, to time.Time) ([]point, error) {
	base, _ := url.Parse(baseURL)
	token := ""
	for _, ck := range c.http.Jar.Cookies(base) {
		if ck.Name == "csrftoken" {
			token = ck.Value
		}
	}
	body, err := c.do(http.MethodPost, baseURL+"/api/station-details/graph/v2?"+url.Values{
		"id":               {id},
		"fueltype_group":   {strconv.Itoa(fuelID)},
		"start":            {from.UTC().Format(time.RFC3339)},
		"end":              {to.UTC().Format(time.RFC3339)},
		"closed_intervals": {"0"},
	}.Encode(), map[string]string{"X-CSRFToken": token, "Referer": c.listURL})
	if err != nil {
		return nil, err
	}
	var graphs [][]point // one per requested fuel
	if err := json.Unmarshal(body, &graphs); err != nil {
		return nil, fmt.Errorf("unexpected price history: %w", err)
	}
	if len(graphs) == 0 {
		return nil, nil
	}
	return graphs[0], nil
}

var (
	cardRe    = regexp.MustCompile(`(?s)<a href="/tankstelle_details/(\d+)"(.*?)</a>`)
	priceRe   = regexp.MustCompile(`(?s)class="price-text[^"]*">\s*(\d+\.\d+)\s*(?:<sup>\s*(\d)\s*</sup>)?`)
	closedRe  = regexp.MustCompile(`class="no-price-text`)
	nameRe    = regexp.MustCompile(`(?s)class="fuel-station-location-name">(.*?)</span>`)
	streetRe  = regexp.MustCompile(`(?s)class="fuel-station-location-street">(.*?)</div>`)
	cityRe    = regexp.MustCompile(`(?s)class="fuel-station-location-city">(.*?)</div>`)
	distRe    = regexp.MustCompile(`(?s)class="fuel-station-location-distance[^"]*">(.*?)</div>`)
	changedRe = regexp.MustCompile(`(?s)class="price-changed">(.*?)</span>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
)

// ponytail: regexes over the server-rendered cards; switch to x/net/html if the markup gets less regular.
func parseStations(page string) ([]station, error) {
	cards := cardRe.FindAllStringSubmatch(page, -1)
	if len(cards) == 0 {
		return nil, errors.New("no stations found, check location, fuel and radius")
	}
	var out []station
	closed := 0
	for _, card := range cards {
		first := func(re *regexp.Regexp) string {
			if m := re.FindStringSubmatch(card[2]); m != nil {
				return clean(m[1])
			}
			return ""
		}
		m := priceRe.FindStringSubmatch(card[2])
		if m == nil {
			if closedRe.MatchString(card[2]) {
				closed++
			}
			continue
		}
		price, err := strconv.ParseFloat(m[1]+m[2], 64)
		if err != nil {
			return nil, err
		}
		var changed []string
		for _, c := range changedRe.FindAllStringSubmatch(card[2], -1) {
			if s := clean(c[1]); s != "geändert" {
				changed = append(changed, s)
			}
		}
		out = append(out, station{
			ID: card[1], Price: price, Name: first(nameRe), Street: first(streetRe),
			City: first(cityRe), Distance: first(distRe), Changed: strings.Join(changed, " "),
		})
	}
	if len(out) == 0 {
		if closed > 0 {
			return nil, fmt.Errorf("all %d stations are closed right now, try a larger radius", closed)
		}
		return nil, errors.New("could not read any prices, clever-tanken.de probably changed its layout")
	}
	slices.SortStableFunc(out, func(a, b station) int { return cmp.Compare(a.Price, b.Price) })
	return out, nil
}

// clean turns an HTML fragment into one line of text. Control characters are
// dropped so that the website cannot send escape sequences to the terminal.
func clean(s string) string {
	s = html.UnescapeString(tagRe.ReplaceAllString(s, " "))
	s = strings.Join(strings.Fields(s), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
