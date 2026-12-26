{
  description = "bit8bytes: Modern software solutions for digital school administration.";
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.05";
  inputs.nixpkgs-unstable.url = "github:NixOS/nixpkgs/nixos-unstable";
  outputs =
    {
      self,
      nixpkgs,
      nixpkgs-unstable,
    }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in
    {
      # Local development shell with all required tools.
      # Use `nix develop` to open the dev shell.
      devShells = forAllSystems (system: {
        default = import ./nixos/shell.nix {
          pkgs = nixpkgs-unstable.legacyPackages.${system};
        };
      });

      formatter = forAllSystems (system: nixpkgs.legacyPackages.${system}.nixfmt);

      nixosModules.www = import ./nixos/module.nix { inherit self; };

      # Go binaries and Docker images built with Nix for all supported systems.
      packages = forAllSystems (system: {
        www = import ./nixos/www.nix {
          buildpkgs = nixpkgs-unstable.legacyPackages.${system};
          version = self.rev or self.dirtyRev or "dev";
        };
        crm = import ./nixos/crm.nix {
          buildpkgs = nixpkgs-unstable.legacyPackages.${system};
          version = self.rev or self.dirtyRev or "dev";
        };
      });
    };
}
