## test: run tests
.PHONY: test
test: test/go

## test/go: run tests
.PHONY: test/go
test/go:
	go test -shuffle=on -short -failfast -vet=off -race -timeout 15s -covermode=atomic -coverprofile=/tmp/profile.out ./...