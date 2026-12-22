package main

import (
	"net/http"

	"github.com/bit8bytes/bit8bytes/assets"
)

func (app *application) routes() http.Handler {
	antiCSRF := http.NewCrossOriginProtection()
	logRequest := newRequestLogger(app.logger)
	recoverPanic := newPanicRecoverer(app.logger)

	htmlMux := http.NewServeMux()
	htmlMux.Handle("GET /assets/", assets.ServeStaticFiles())
	htmlMux.Handle("GET /favicon.ico", http.RedirectHandler("/assets/img/favicon-48.png", http.StatusMovedPermanently))
	htmlMux.HandleFunc("/", app.html.Handle(app.getLanding))
	htmlMux.HandleFunc("GET /imprint", app.html.Handle(app.getImprint))
	htmlMux.HandleFunc("GET /privacy", app.html.Handle(app.getPrivacy))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", getSitemapXml)
	mux.HandleFunc("GET /robots.txt", getRobotsTxt)
	mux.HandleFunc("GET /llms.txt", getLlmsTxt)
	mux.Handle("/", withSecurityHeaders(withMaxBodySize(antiCSRF.Handler(htmlMux))))

	return withTrace(
		withNonce(
			recoverPanic.handler(
				logRequest.handler(mux))))
}
