package main

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	colWidth    = 22
	colGap      = 2
	graphHeight = 5
)

// render draws the stations next to each other, wrapping to the terminal width.
func render(stations []station, from, to time.Time, width int, color bool) string {
	lo, hi := priceRange(stations)
	perRow := max(1, (width+colGap)/(colWidth+colGap))

	var b strings.Builder
	for start := 0; start < len(stations); start += perRow {
		row := stations[start:min(start+perRow, len(stations))]
		line := func(style string, cell func(i int, s station) string) {
			var l strings.Builder
			for i, s := range row {
				text := pad(cell(start+i, s))
				if color && style != "" {
					text = "\x1b[" + style + "m" + text + "\x1b[0m"
				}
				l.WriteString(text + strings.Repeat(" ", colGap))
			}
			b.WriteString(strings.TrimRight(l.String(), " ") + "\n")
		}
		line("1", func(i int, s station) string { return fmt.Sprintf("%d. %s", i+1, s.Name) })
		line("1;32", func(_ int, s station) string { return fmt.Sprintf("%.3f €", s.Price) })
		line("", func(_ int, s station) string { return s.Street })
		line("", func(_ int, s station) string { return s.City })
		line("", func(_ int, s station) string { return s.Distance })
		line("2", func(_ int, s station) string { return s.Changed })
		graphs := make([][]string, len(row))
		for i, s := range row {
			graphs[i] = graph(s.History, from, to, lo, hi)
		}
		for y := range graphHeight {
			line("36", func(i int, _ station) string { return graphs[i-start][y] })
		}
		line("2", func(_ int, s station) string {
			l, h := priceRange([]station{s})
			if l > h {
				return "no price history"
			}
			return fmt.Sprintf("low %.3f high %.3f", l, h)
		})
		b.WriteString("\n")
	}
	if lo <= hi {
		fmt.Fprintf(&b, "Graphs: %s to %s, shared scale %.3f to %.3f €\n",
			from.Format("02.01. 15:04"), to.Format("02.01. 15:04"), lo, hi)
	}
	return b.String()
}

// priceRange returns lo > hi if there is no history at all.
func priceRange(stations []station) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for _, s := range stations {
		for _, p := range s.History {
			lo, hi = min(lo, p.Price), max(hi, p.Price)
		}
	}
	return lo, hi
}

// graph draws the prices as bars, top line first. Prices stay valid until the
// next change, so every column shows the last price known at its end.
func graph(history []point, from, to time.Time, lo, hi float64) []string {
	const levels = graphHeight * 8
	lines := make([][]rune, graphHeight)
	for y := range lines {
		lines[y] = []rune(strings.Repeat(" ", colWidth))
	}
	for x := range colWidth {
		end := from.Add(to.Sub(from) * time.Duration(x+1) / colWidth)
		level := 0
		for _, p := range history { // sorted by time
			if p.Time.After(end) {
				break
			}
			level = 1
			if hi > lo {
				level += int(math.Round((p.Price - lo) / (hi - lo) * (levels - 1)))
			}
		}
		for y := range lines {
			if fill := min(8, level-(graphHeight-1-y)*8); fill > 0 {
				lines[y][x] = '▁' + rune(fill-1)
			}
		}
	}
	out := make([]string, graphHeight)
	for y, l := range lines {
		out[y] = string(l)
	}
	return out
}

// pad cuts or fills s to exactly colWidth runes.
func pad(s string) string {
	r := []rune(s)
	if len(r) > colWidth {
		return string(r[:colWidth-1]) + "…"
	}
	return s + strings.Repeat(" ", colWidth-len(r))
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// ponytail: asks stty instead of pulling in x/term; falls back to all five side by side.
func terminalWidth() int {
	if isTerminal(os.Stdout) {
		cmd := exec.Command("stty", "size")
		cmd.Stdin = os.Stdout // stty reads the size from its stdin
		if out, err := cmd.Output(); err == nil {
			var rows, cols int
			if _, err := fmt.Sscan(string(out), &rows, &cols); err == nil && cols > 0 {
				return cols
			}
		}
	}
	return topN * (colWidth + colGap)
}
