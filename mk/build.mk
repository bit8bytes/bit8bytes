## nix/build/www: build the Go binary with Nix
.PHONY: nix/build/www
nix/build/www:
	nix build .#www