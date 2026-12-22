package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/bit8bytes/x/httperr"
	"github.com/bit8bytes/x/nonce"
)

type templateData struct {
	Nonce nonce.Nonce
	Year  int
}

func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		Nonce: nonce.From(r.Context()),
		Year:  time.Now().Year(),
	}
}

func (app *application) getLanding(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/landing.tmpl", app.newTemplateData(r))
}

func (app *application) getImprint(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/imprint.tmpl", app.newTemplateData(r))
}

func (app *application) getPrivacy(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/privacy.tmpl", app.newTemplateData(r))
}

func getRobotsTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = fmt.Fprint(w, "User-agent: *\nAllow: /\n")
}
