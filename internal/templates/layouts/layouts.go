// Package layouts defines the available page layouts.
package layouts

// Layout groups a layout template file with the partials glob it requires.
// Partials is a glob pattern; leave empty when the layout needs no partials.
type Layout struct {
	File     string
	Partials string
}

// Landing renders the public landing page with header and footer partials.
var Landing = Layout{File: "layouts/landing.tmpl", Partials: "partials/*.tmpl"}

// Center renders the full HTML shell with a simple centered body.
var Center = Layout{File: "layouts/center.tmpl"}
