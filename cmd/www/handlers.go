// Package main is the entry point for the bit8bytes web server.
package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/bit8bytes/x/httperr"
	"github.com/bit8bytes/x/nonce"
)

type templateData struct {
	Nonce       nonce.Nonce
	Year        int
	CurrentPath string
}

func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		Nonce:       nonce.From(r.Context()),
		Year:        time.Now().Year(),
		CurrentPath: r.URL.Path,
	}
}

func (app *application) getStart(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/start.tmpl", app.newTemplateData(r))
}

func (app *application) getImprint(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/imprint.tmpl", app.newTemplateData(r))
}

func (app *application) getPrivacy(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/privacy.tmpl", app.newTemplateData(r))
}

func (app *application) getMission(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/mission.tmpl", app.newTemplateData(r))
}

func (app *application) getOffering(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/offering.tmpl", app.newTemplateData(r))
}

func (app *application) getAbout(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/about.tmpl", app.newTemplateData(r))
}

func (app *application) getCareers(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/careers.tmpl", app.newTemplateData(r))
}

func getRobotsTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = fmt.Fprint(w, "User-agent: *\nAllow: /\n\nSitemap: https://bit8bytes.com/sitemap.xml\n")
}

func getSitemapXML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>https://bit8bytes.com/</loc>
    <changefreq>monthly</changefreq>
    <priority>1.0</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/mission</loc>
    <changefreq>monthly</changefreq>
    <priority>0.8</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/offering</loc>
    <changefreq>monthly</changefreq>
    <priority>0.8</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/about</loc>
    <changefreq>monthly</changefreq>
    <priority>0.6</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/careers</loc>
    <changefreq>monthly</changefreq>
    <priority>0.5</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/imprint</loc>
    <changefreq>yearly</changefreq>
    <priority>0.1</priority>
  </url>
  <url>
    <loc>https://bit8bytes.com/privacy</loc>
    <changefreq>yearly</changefreq>
    <priority>0.1</priority>
  </url>
</urlset>`)
}

func getLLMSTxt(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	fmt.Fprintln(w, "# bit8bytes")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "> bit8bytes entwickelt einfache, sichere Software für Schulen – Open Source, made in Baden-Württemberg.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Unser Auftrag")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Schulen kämpfen täglich mit Prozessen, die zwischen den Systemen fallen. bit8bytes entwickelt Software, die genau dort ansetzt – einfach, schlank, sicher. Kein überladenes Alles-in-einem, sondern ein System, das wächst, wenn Schulen es brauchen.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Unser Angebot")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Software und Service aus einer Hand. Schulträger zahlen eine feste Monatspauschale pro Modul – unabhängig von der Schüleranzahl. Keine US-Cloud, kein Vendor-Lock-in. Die Software läuft im Rechenzentrum des Schulträgers.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Unser Produkt StudentOS bringt schulübergreifende Prozesse auf eine verlässliche digitale Grundlage.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Kontakt")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "[hello@bit8bytes.com](mailto:hello@bit8bytes.com)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Weitere Seiten")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "- [Startseite](https://bit8bytes.com/): Überblick über bit8bytes")
	fmt.Fprintln(w, "- [Unser Auftrag](https://bit8bytes.com/mission): Warum wir existieren und was uns antreibt")
	fmt.Fprintln(w, "- [Unser Angebot](https://bit8bytes.com/offering): Modell, Vorgehen und StudentOS")
	fmt.Fprintln(w, "- [Wer wir sind](https://bit8bytes.com/about): Team und Hintergrund")
	fmt.Fprintln(w, "- [Karriere](https://bit8bytes.com/careers): Mitarbeiten bei bit8bytes")
	fmt.Fprintln(w, "- [Impressum](https://bit8bytes.com/imprint)")
	fmt.Fprintln(w, "- [Datenschutzerklärung](https://bit8bytes.com/privacy)")
}
