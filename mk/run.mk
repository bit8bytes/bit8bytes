## run/www: run the web application with live reload
.PHONY: run/www
run/www:
	reflex -s -r '\.(go|tmpl|js|css|svg|tmpl)$$' -- go run ./cmd/www server

## run/crm: run the CRM application with live reload
.PHONY: run/crm
run/crm:
	reflex -s -r '\.go$$' -- go run -tags sqlite ./cmd/crm server