## lint: run linters
.PHONY: lint
lint:
	golangci-lint run --fix ./...

## test: run tests
.PHONY: test
test:
	go test -shuffle=on -short -vet=off -race -timeout 15s -covermode=atomic -coverprofile=/tmp/profile.out ./...

## fix: run go fix
.PHONY: fix
fix:
	go fix ./...

## verify: run tests, linters, and verify dependencies
.PHONY: verify
verify: fix lint test
	go mod verify

## nix/check: check if the Nix build works
.PHONY: nix/check
nix/check:
	nix flake check --all-systems
