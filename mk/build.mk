## build: build all Go binaries with Nix
.PHONY: build
build: build/www build/crm

## build/www: build the Go binary with Nix
.PHONY: build/www
build/www:
	nix build .#www

## build/crm: build the CRM binary with Nix
.PHONY: build/crm
build/crm:
	nix build .#crm