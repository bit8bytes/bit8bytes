## nix/build/www: build the Go binary with Nix
.PHONY: nix/build/www
nix/build/www:
	nix build .#www

## nix/build/crm: build the CRM binary with Nix
.PHONY: nix/build/crm
nix/build/crm:
	nix build .#crm