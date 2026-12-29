# tanken

Shows the five cheapest open fuel stations around you, side by side, with a graph of their recent prices.
The data comes from [clever-tanken.de](https://www.clever-tanken.de).

```
$ tanken
Diesel around 53111 (5 km)

1. bft                     2. Mundorf Tank            3. SVG-Nordrhein eG
1.979 €                    1.979 €                    1.979 €
Kölnstr. 10-16             Hertzstr. 4                Potsdamer Platz 7
53111 Bonn                 53844 Troisdorf            53119 Bonn
0.3 km                     4.6 km                     1.5 km
Heute vor 7 Std.           Heute vor 6 Std.           Heute vor 4 Std.
2.219┤                     2.219┤                     2.219┤
     │                          │          ▇▇              │          █
2.094┤                     2.094┤          ██         2.094┤          █
     │          ▇▇              │          ██              │          █▇▇
1.969┤▄▄▄▄▄▄▄▄▁▁██▄▃▃▃▃▃▃  1.969┤▄▄▄▄▄▄▄▄▁▁██▇▃▃▃▃▃▃  1.969┤▄▄▄▄▄▄▄▄▄▁███▆▆▃▃▃▃
     └┬────────┬────────┬       └┬────────┬────────┬       └┬────────┬────────┬
      22:59  10:59  22:59        22:59  10:59  22:59        22:59  10:59  22:59
low 1.969 high 2.209       low 1.969 high 2.219       low 1.969 high 2.209

...
```

In a terminal the graphs are colored from green (cheap) to red (expensive). Set `NO_COLOR=1` to turn that off.

## Usage

The first run asks for location, fuel and radius and saves them to `~/.config/tanken/config.json`.

```sh
tanken                              # use the config
tanken -days 7                      # a week of price history
tanken -location 50667 -fuel diesel # override the config once
tanken -configure                   # ask again
tanken -help
```

## Installation

### Homebrew

```sh
brew tap alexanderwallau/tanken https://github.com/alexanderwallau/tanken
brew install tanken        # after the first release
brew install --HEAD tanken # from main
```

### Nix

```sh
nix run github:alexanderwallau/tanken
```

Intel Macs are no longer supported by nixpkgs unstable, use Homebrew there.

With home-manager, add the input `tanken.url = "github:alexanderwallau/tanken";` and:

```nix
{
  imports = [ inputs.tanken.homeManagerModules.default ];

  programs.tanken = {
    enable = true;
    # Leave settings out to be asked on first run instead.
    settings = {
      location = "53111 Bonn";
      fuel = "e10"; # diesel, e10, e5, superplus, premium-diesel, truck-diesel, lpg, cng
      radius = 5; # 1, 2, 5, 10, 15, 20, 25
    };
  };
}
```

### Go

```sh
go install github.com/alexanderwallau/tanken@latest
```

