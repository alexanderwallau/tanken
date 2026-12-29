// Command tanken shows the cheapest fuel stations nearby, using clever-tanken.de.
package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"
)

const topN = 5

//go:embed version.txt
var versionFile string

func version() string { return strings.TrimSpace(versionFile) }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tanken:", err)
		os.Exit(1)
	}
}

func run() error {
	location := flag.String("location", "", "postcode and/or city, overrides the config")
	fuelKey := flag.String("fuel", "", "overrides the config, one of: "+fuelKeys())
	radius := flag.Int("radius", 0, fmt.Sprintf("in km, overrides the config, one of: %v", radii))
	days := flag.Int("days", 1, "days of price history to show, 1 to 30")
	configure := flag.Bool("configure", false, "ask for the configuration again")
	showVersion := flag.Bool("version", false, "print the version")
	flag.Parse()

	if *showVersion {
		fmt.Println("tanken", version())
		return nil
	}
	if flag.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q, see tanken -help", flag.Arg(0))
	}
	if *days < 1 || *days > 30 {
		return errors.New("-days must be between 1 and 30")
	}

	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := loadConfig(path)
	missing := errors.Is(err, fs.ErrNotExist)
	if err != nil && !missing && !*configure {
		return err
	}
	if *configure || (missing && *location == "") {
		if !isTerminal(os.Stdin) {
			return fmt.Errorf("no config at %s, run tanken in a terminal or pass -location", path)
		}
		if cfg, err = setup(os.Stdin, os.Stdout, cfg); err != nil {
			return err
		}
		if err := saveConfig(path, cfg); err != nil {
			return fmt.Errorf("saving config (is it managed by home-manager?): %w", err)
		}
		fmt.Printf("Saved to %s\n\n", path)
	}
	if *location != "" {
		cfg.Location = *location
	}
	if *fuelKey != "" {
		cfg.Fuel = *fuelKey
	}
	if *radius != 0 {
		cfg.Radius = *radius
	}
	if err := cfg.validate(); err != nil {
		return err
	}

	c := newClient()
	stations, err := c.stations(cfg)
	if err != nil {
		return err
	}
	stations = stations[:min(topN, len(stations))]

	to := time.Now()
	from := to.AddDate(0, 0, -*days)
	fuel := fuelByKey(cfg.Fuel)
	errs := make([]error, len(stations))
	var wg sync.WaitGroup
	for i := range stations {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stations[i].History, errs[i] = c.history(stations[i].ID, fuel.id, from, to)
		}()
	}
	wg.Wait()

	fmt.Printf("%s around %s (%d km)\n\n", fuel.name, cfg.Location, cfg.Radius)
	color := isTerminal(os.Stdout) && os.Getenv("NO_COLOR") == ""
	fmt.Print(render(stations, from, to, terminalWidth(), color))
	// Prices are still useful without the graphs, so only warn.
	if err := errors.Join(errs...); err != nil {
		fmt.Fprintln(os.Stderr, "tanken: some price histories are missing:", err)
	}
	return nil
}
