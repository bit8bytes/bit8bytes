## fmt: format source files
.PHONY: fmt
fmt: fmt/go fmt/tmpl fix

## fmt/go: format Go source files
.PHONY: fmt/go
fmt/go:
	go fmt ./...

## fmt/tmpl: format .tmpl files with djlint
.PHONY: fmt/tmpl
fmt/tmpl:
	djlint . --extension=tmpl --profile=golang --reformat --quiet --warn

## fix: update Go source for API and language changes
.PHONY: fix
fix:
	go fix ./...

