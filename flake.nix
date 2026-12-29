{
  description = "Cheapest fuel stations nearby in your terminal, using clever-tanken.de";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      # nixpkgs unstable no longer supports x86_64-darwin
      supportedSystems = [ "aarch64-darwin" "aarch64-linux" "x86_64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs supportedSystems (system: f nixpkgs.legacyPackages.${system});
      package = { lib, buildGoModule }: buildGoModule {
        pname = "tanken";
        version = lib.trim (builtins.readFile ./version.txt);
        src = self;
        vendorHash = null; # no dependencies

        meta = {
          description = "Cheapest fuel stations nearby in your terminal, using clever-tanken.de";
          homepage = "https://github.com/alexanderwallau/tanken";
          license = lib.licenses.mit;
          mainProgram = "tanken";
        };
      };
    in
    {
      formatter = forAllSystems (pkgs: pkgs.nixpkgs-fmt);

      packages = forAllSystems (pkgs: rec {
        tanken = pkgs.callPackage package { };
        default = tanken;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell { packages = [ pkgs.go pkgs.gopls ]; };
      });

      overlays.default = final: _: { tanken = final.callPackage package { }; };

      homeManagerModules.default = { config, lib, pkgs, ... }:
        let
          cfg = config.programs.tanken;
          json = pkgs.formats.json { };
        in
        {
          options.programs.tanken = {
            enable = lib.mkEnableOption "tanken";

            package = lib.mkOption {
              type = lib.types.package;
              default = pkgs.callPackage package { };
              defaultText = lib.literalMD "the package from this flake";
              description = "The tanken package to use.";
            };

            settings = lib.mkOption {
              default = null;
              description = ''
                Written to {file}`$XDG_CONFIG_HOME/tanken/config.json`.
                If null, tanken asks on first run and manages the file itself.
              '';
              type = lib.types.nullOr (lib.types.submodule {
                options = {
                  location = lib.mkOption {
                    type = lib.types.nonEmptyStr;
                    example = "53111 Bonn";
                    description = "Postcode and/or city.";
                  };
                  # Keep the enums in sync with config.go.
                  fuel = lib.mkOption {
                    type = lib.types.enum [ "diesel" "e10" "e5" "superplus" "premium-diesel" "truck-diesel" "lpg" "cng" ];
                    default = "e10";
                    description = "Fuel type.";
                  };
                  radius = lib.mkOption {
                    type = lib.types.enum [ 1 2 5 10 15 20 25 ];
                    default = 5;
                    description = "Search radius in km.";
                  };
                };
              });
            };
          };

          config = lib.mkIf cfg.enable {
            home.packages = [ cfg.package ];
            xdg.configFile."tanken/config.json" = lib.mkIf (cfg.settings != null) {
              source = json.generate "tanken-config.json" cfg.settings;
            };
          };
        };
    };
}
