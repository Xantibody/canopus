{
  description = "canopus: render a Carina plan as a dyff-style pull request comment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    inputs:
    inputs.flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      imports = [ inputs.treefmt-nix.flakeModule ];

      perSystem =
        { config, pkgs, ... }:
        {
          packages.default = pkgs.buildGoModule {
            pname = "canopus";
            # Nothing is released yet.
            version = "0-unstable";
            src = ./.;
            # canopus uses only the standard library.
            vendorHash = null;
            meta = {
              description = "Render a Carina plan as a dyff-style pull request comment";
              license = pkgs.lib.licenses.mit;
              mainProgram = "canopus";
            };
          };

          devShells.default = pkgs.mkShell {
            inputsFrom = [ config.treefmt.build.devShell ];
            packages = [
              pkgs.go
              pkgs.golangci-lint
              pkgs.gopls
              pkgs.just
              pkgs.typos
              pkgs.zizmor
            ];
            # Use the Go from nixpkgs. Without this, a newer `go`/`toolchain` line in
            # go.mod makes the go command download a toolchain outside Nix.
            GOTOOLCHAIN = "local";
          };

          treefmt = {
            projectRootFile = "flake.nix";
            programs = {
              nixfmt.enable = true;
              statix.enable = true;
              deadnix.enable = true;
              just.enable = true;
              actionlint.enable = true;
              gofumpt.enable = true;
              oxfmt.enable = true;
            };
          };
        };
    };
}
