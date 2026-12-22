// Package pages references all available application pages.
//
// Pages can be used by importing this package and referencing the page
// e.g. pages.Name.
//
// A page has two elements: the page file itself and the layout.
// Partials are owned by the layout, not the page.
package pages

import (
	"github.com/bit8bytes/bit8bytes/internal/templates/layouts"
)

// Page holds the template file path and the layout used to render it.
type Page struct {
	Layout layouts.Layout
	File   string
}

// All is populated automatically as each page var is declared via newPage.
var All []Page

func newPage(file string, layout layouts.Layout) Page {
	p := Page{File: file, Layout: layout}
	All = append(All, p)
	return p
}

var (
	// Landing is the public landing page (English).
	Landing = newPage("pages/landing.tmpl", layouts.Landing)

	// Imprint is the legal imprint page.
	Imprint = newPage("pages/imprint.tmpl", layouts.Landing)

	// Privacy is the privacy policy page.
	Privacy = newPage("pages/privacy.tmpl", layouts.Landing)

	// NotFound is the 404 page.
	NotFound = newPage("pages/not-found.tmpl", layouts.Center)

	// Error is the generic error page.
	Error = newPage("pages/error.tmpl", layouts.Center)
)
