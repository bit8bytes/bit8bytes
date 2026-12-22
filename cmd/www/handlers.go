package main

import (
	"fmt"
	"net/http"

	"github.com/bit8bytes/bit8bytes/internal/httperr"
	"github.com/bit8bytes/bit8bytes/internal/templates/pages"
)

func (app *application) getLanding(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, pages.Landing, app.html.TemplateData(r))
}

func (app *application) getImprint(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, pages.Imprint, app.html.TemplateData(r))
}

func (app *application) getPrivacy(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, pages.Privacy, app.html.TemplateData(r))
}

func getRobotsTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = fmt.Fprint(w, "User-agent: *\nAllow: /\n")
}
