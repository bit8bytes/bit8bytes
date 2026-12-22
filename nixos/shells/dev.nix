# This module defines the available packages in the dev shell.
# Use `nix develop` to open the dev shell.
{ pkgs, ... }:
pkgs.mkShellNoCC {
  packages = with pkgs; [
    git
    go
    reflex
    prettier
    golangci-lint
  ];
  shellHook = ''
    echo "Welcome to the dev shell! All required tools are available."
  '';
}
