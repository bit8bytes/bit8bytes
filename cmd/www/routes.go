package main

import (
	"net/http"

	"github.com/bit8bytes/bit8bytes/assets"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /assets/", assets.ServeStaticFiles())
	mux.Handle("GET /favicon.ico", http.RedirectHandler("/assets/img/favicon-48.png", http.StatusMovedPermanently))
	mux.HandleFunc("GET /robots.txt", getRobotsTxt)

	mux.HandleFunc("/", app.html.Handle(app.getLanding))
	mux.HandleFunc("GET /imprint", app.html.Handle(app.getImprint))
	mux.HandleFunc("GET /privacy", app.html.Handle(app.getPrivacy))

	antiCSRF := http.NewCrossOriginProtection()
	logRequest := newRequestLogger(app.logger)
	recoverPanic := newPanicRecoverer(app.logger)

	return withTrace(
		withNonce(
			recoverPanic.handler(
				logRequest.handler(
					withSecurityHeaders(
						withMaxBodySize(
							antiCSRF.Handler(mux)))))))
}
