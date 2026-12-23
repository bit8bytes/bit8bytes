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
	htmlMux.HandleFunc("/", app.html.Handle(app.getStart))
	htmlMux.HandleFunc("GET /imprint", app.html.Handle(app.getImprint))
	htmlMux.HandleFunc("GET /privacy", app.html.Handle(app.getPrivacy))
	htmlMux.HandleFunc("GET /mission", app.html.Handle(app.getMission))
	htmlMux.HandleFunc("GET /offering", app.html.Handle(app.getOffering))
	htmlMux.HandleFunc("GET /about", app.html.Handle(app.getAbout))
	htmlMux.HandleFunc("GET /careers", app.html.Handle(app.getCareers))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /sitemap.xml", getSitemapXML)
	mux.HandleFunc("GET /robots.txt", getRobotsTxt)
	mux.HandleFunc("GET /llms.txt", getLLMSTxt)
	mux.Handle("/", withSecurityHeaders(withMaxBodySize(antiCSRF.Handler(htmlMux))))

	return withTrace(
		withNonce(
			recoverPanic.handler(
				logRequest.handler(mux))))
}
