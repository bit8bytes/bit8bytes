## lint: run linters
.PHONY: lint
lint:
	golangci-lint run ./...

## lint/fix: run linters and apply fixes
.PHONY: lint/fix
lint/fix:
	golangci-lint run --fix ./...

## verify: run linters, tests, and verify dependencies
.PHONY: verify
verify: lint test
	go mod verify

## nix/check: check if the Nix build works
.PHONY: nix/check
nix/check:
	nix flake check --all-systems
