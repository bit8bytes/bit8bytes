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

func (app *application) getLanding(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/landing.tmpl", app.newTemplateData(r))
}

func (app *application) getImprint(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/imprint.tmpl", app.newTemplateData(r))
}

func (app *application) getPrivacy(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/privacy.tmpl", app.newTemplateData(r))
}

func (app *application) getProduct(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/product.tmpl", app.newTemplateData(r))
}

func (app *application) getOperatingModels(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/operating-models.tmpl", app.newTemplateData(r))
}

func (app *application) getFAQ(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/faq.tmpl", app.newTemplateData(r))
}

func (app *application) getAbout(w http.ResponseWriter, r *http.Request) *httperr.Error {
	return app.html.Render(w, r, http.StatusOK, "pages/about.tmpl", app.newTemplateData(r))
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
	fmt.Fprintln(w, "> bit8bytes entwickelt moderne Software für die digitale Schulverwaltung in Baden-Württemberg.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Produkt: StudentOS")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "StudentOS ist eine schulübergreifende Verwaltungsplattform für den vollständigen Lebenszyklus von Schülerinnen und Schülern an berufsvorbereitenden Bildungsgängen. Die Plattform deckt Anmeldung, schulübergreifende Zuweisung und Datenexport nach ASV-BW ab. Sie läuft vollständig Open Source im eigenen Rechenzentrum des Schulträgers – ohne Cloud-Abhängigkeit, ohne Telemetrie.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Unterstützte Bildungsgänge: AVdual, AV-P, VABO.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "- [StudentOS – Produktübersicht](https://bit8bytes.com/product): Module und Funktionsumfang")
	fmt.Fprintln(w, "- [Betriebsmodelle](https://bit8bytes.com/operating-models): Enterprise- und Open-Source-Optionen für Schulträger")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Beschaffung")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "StudentOS ist über EVB-IT-Verträge (Dienstleistung, Erstellung, Pflege S) beschaffbar. Damit ist der Vergabeprozess für öffentliche Träger rechtssicher und ohne aufwendige Ausschreibung abbildbar.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Lizenzierung")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Feste Pflegepauschale pro Modul. Keine nutzerabhängigen oder schulabhängigen Kosten. Kein Vendor-Lock-in.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Datenschutz & Betrieb")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Alle Schülerdaten werden ausschließlich auf den Systemen des Schulträgers verarbeitet. DSGVO-konform, ohne Abhängigkeit von US-Cloud-Anbietern.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Kontakt")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "[hello@bit8bytes.com](mailto:hello@bit8bytes.com)")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "## Weitere Seiten")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "- [Startseite](https://bit8bytes.com/): Überblick über bit8bytes und StudentOS")
	fmt.Fprintln(w, "- [FAQ](https://bit8bytes.com/faq): Häufige Fragen zu AVdual, VABO, AV-P und StudentOS")
	fmt.Fprintln(w, "- [Über uns](https://bit8bytes.com/about): Team, Modell und Vorgehen")
	fmt.Fprintln(w, "- [Impressum](https://bit8bytes.com/imprint)")
	fmt.Fprintln(w, "- [Datenschutzerklärung](https://bit8bytes.com/privacy)")
}
