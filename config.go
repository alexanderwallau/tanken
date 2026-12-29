package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type config struct {
	Location string `json:"location"`
	Fuel     string `json:"fuel"`
	Radius   int    `json:"radius"`
}

type fuel struct {
	key, name string
	id        int // "spritsorte" on clever-tanken.de
}

// Keep in sync with the enums in flake.nix.
var (
	fuels = []fuel{
		{"diesel", "Diesel", 3},
		{"e10", "Super E10", 5},
		{"e5", "Super E5", 7},
		{"superplus", "SuperPlus", 6},
		{"premium-diesel", "Premium Diesel", 12},
		{"truck-diesel", "LKW-Diesel", 2},
		{"lpg", "LPG", 1},
		{"cng", "CNG", 8},
	}
	radii = []int{1, 2, 5, 10, 15, 20, 25} // the only ones the website offers
)

func fuelByKey(key string) *fuel {
	for i := range fuels {
		if fuels[i].key == key {
			return &fuels[i]
		}
	}
	return nil
}

func (c config) validate() error {
	if strings.TrimSpace(c.Location) == "" {
		return errors.New("location must not be empty")
	}
	if fuelByKey(c.Fuel) == nil {
		return fmt.Errorf("unknown fuel %q, use one of: %s", c.Fuel, fuelKeys())
	}
	if !slices.Contains(radii, c.Radius) {
		return fmt.Errorf("unsupported radius %d, use one of: %v", c.Radius, radii)
	}
	return nil
}

func fuelKeys() string {
	keys := make([]string, len(fuels))
	for i, f := range fuels {
		keys[i] = f.key
	}
	return strings.Join(keys, ", ")
}

// configPath is ~/.config on macOS too, so that home-manager's xdg.configFile
// works everywhere.
func configPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "tanken", "config.json"), nil
}

func loadConfig(path string) (config, error) {
	cfg := config{Fuel: "e10", Radius: 5}
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

func saveConfig(path string, cfg config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// setup asks for the configuration. cur provides the defaults.
func setup(in io.Reader, out io.Writer, cur config) (config, error) {
	sc := bufio.NewScanner(in)
	// ask repeats the question until set accepts the answer; empty means default.
	ask := func(question, def string, set func(string) bool) error {
		for {
			fmt.Fprintf(out, "%s", question)
			if def != "" {
				fmt.Fprintf(out, " [%s]", def)
			}
			fmt.Fprint(out, ": ")
			if !sc.Scan() {
				return errors.Join(errors.New("setup aborted"), sc.Err())
			}
			answer := strings.TrimSpace(sc.Text())
			if answer == "" {
				answer = def
			}
			if set(answer) {
				return nil
			}
			fmt.Fprintln(out, "  Sorry, that is not a valid answer.")
		}
	}

	if err := ask("Location (postcode is most precise, e.g. 53111 or \"53111 Bonn\")", cur.Location, func(s string) bool {
		cur.Location = s
		return s != ""
	}); err != nil {
		return cur, err
	}
	fmt.Fprintln(out, "Fuel:")
	for i, f := range fuels {
		fmt.Fprintf(out, "  %d) %s\n", i+1, f.name)
	}
	if err := ask("Number or name", cur.Fuel, func(s string) bool {
		if n, err := strconv.Atoi(s); err == nil && n >= 1 && n <= len(fuels) {
			s = fuels[n-1].key
		}
		cur.Fuel = strings.ToLower(s)
		return fuelByKey(cur.Fuel) != nil
	}); err != nil {
		return cur, err
	}
	err := ask(fmt.Sprintf("Radius in km %v", radii), strconv.Itoa(cur.Radius), func(s string) bool {
		n, err := strconv.Atoi(s)
		cur.Radius = n
		return err == nil && slices.Contains(radii, n)
	})
	return cur, err
}
