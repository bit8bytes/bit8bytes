## run/www: run the web application with live reload
.PHONY: run/www
run/www:
	reflex -s -r '\.(go|tmpl|js|css|svg|html)$$' -- go run ./cmd/www server

## fmt/tmpl: format .tmpl files with prettier
.PHONY: fmt/tmpl
fmt/tmpl:
	prettier --write '**/*.tmpl'