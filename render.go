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
	colWidth    = 25 // three columns still fit into 80 characters
	colGap      = 2
	axisWidth   = 6 // "1.979┤"
	graphWidth  = colWidth - axisWidth
	graphHeight = 5
)

// graphColors go from expensive (red) to cheap (green), one per graph line.
var graphColors = [graphHeight]string{"38;5;160", "38;5;208", "38;5;178", "38;5;106", "38;5;34"}

// render draws the stations next to each other, wrapping to the terminal width.
func render(stations []station, from, to time.Time, width int, color bool) string {
	lo, hi := priceRange(stations)
	perRow := max(1, (width+colGap)/(colWidth+colGap))

	var b strings.Builder
	for start := 0; start < len(stations); start += perRow {
		row := stations[start:min(start+perRow, len(stations))]
		paint := func(style, text string) string {
			if !color || style == "" {
				return text
			}
			return "\x1b[" + style + "m" + text + "\x1b[0m"
		}
		// rawLine expects cells that are already colWidth wide.
		rawLine := func(cell func(i int, s station) string) {
			var l strings.Builder
			for i, s := range row {
				l.WriteString(cell(start+i, s) + strings.Repeat(" ", colGap))
			}
			b.WriteString(strings.TrimRight(l.String(), " ") + "\n")
		}
		line := func(style string, cell func(i int, s station) string) {
			rawLine(func(i int, s station) string { return paint(style, pad(cell(i, s))) })
		}
		line("1", func(i int, s station) string { return fmt.Sprintf("%d. %s", i+1, s.Name) })
		line("1;32", func(_ int, s station) string { return fmt.Sprintf("%.3f €", s.Price) })
		line("", func(_ int, s station) string { return s.Street })
		line("", func(_ int, s station) string { return s.City })
		line("", func(_ int, s station) string { return s.Distance })
		line("2", func(_ int, s station) string { return s.Changed })
		if lo <= hi {
			graphs := make([][]string, len(row))
			for i, s := range row {
				graphs[i] = graph(s.History, from, to, lo, hi)
			}
			for y := range graphHeight {
				rawLine(func(i int, _ station) string {
					return paint("2", priceAxis(y, lo, hi)) + paint(graphColors[y], graphs[i-start][y])
				})
			}
			ticks, labels := timeAxis(from, to)
			line("2", func(int, station) string { return ticks })
			line("2", func(int, station) string { return labels })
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
		fmt.Fprintf(&b, "Graphs: price in € from %s to %s, shared scale %.3f to %.3f €\n",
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

// priceAxis returns the part of the price axis left of graph line y.
func priceAxis(y int, lo, hi float64) string {
	switch {
	case y == graphHeight-1:
		return fmt.Sprintf("%.3f┤", lo)
	case y == 0 && hi > lo:
		return fmt.Sprintf("%.3f┤", hi)
	case y == graphHeight/2 && hi > lo:
		return fmt.Sprintf("%.3f┤", (lo+hi)/2)
	}
	return strings.Repeat(" ", axisWidth-1) + "│"
}

// timeAxis returns the axis below a graph and its labels: start, middle and end.
func timeAxis(from, to time.Time) (ticks, labels string) {
	layout := "15:04"
	if to.Sub(from) > 25*time.Hour { // a day has 25 hours when DST ends
		layout = "02.01"
	}
	half := strings.Repeat("─", (graphWidth-3)/2)
	gap := strings.Repeat(" ", (graphWidth-3*len(layout))/2)
	indent := strings.Repeat(" ", axisWidth-1)
	mid := from.Add(to.Sub(from) / 2)
	return indent + "└┬" + half + "┬" + half + "┬",
		indent + " " + from.Format(layout) + gap + mid.Format(layout) + gap + to.Format(layout)
}

// graph draws the prices as bars, top line first. Prices stay valid until the
// next change, so every column shows the last price known at its end.
func graph(history []point, from, to time.Time, lo, hi float64) []string {
	const levels = graphHeight * 8
	lines := make([][]rune, graphHeight)
	for y := range lines {
		lines[y] = []rune(strings.Repeat(" ", graphWidth))
	}
	for x := range graphWidth {
		end := from.Add(to.Sub(from) * time.Duration(x+1) / graphWidth)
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
