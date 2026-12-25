package main

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"log/slog"
	"path/filepath"
)

//go:embed templates
var embedFS embed.FS

type layout struct {
	File     string
	Partials string
}

type page struct {
	file   string
	layout layout
}

func setupLogger(l slog.Level) *slog.Logger {
	level := new(slog.LevelVar)
	level.Set(l)

	opts := &slog.HandlerOptions{
		AddSource:   false,
		Level:       level,
		ReplaceAttr: includeSourceFile,
	}

	return slog.New(slog.NewJSONHandler(log.Writer(), opts))
}

func includeSourceFile(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.SourceKey {
		source := a.Value.Any().(*slog.Source)
		source.File = filepath.Base(source.File)
	}
	return a
}

func templateFuncs() template.FuncMap {
	return template.FuncMap{}
}

func parseTemplates() (*template.Template, map[string]*template.Template, error) {
	layoutLanding := layout{File: "layouts/landing.tmpl", Partials: "partials/*.tmpl"}
	layoutCenter := layout{File: "layouts/center.tmpl"}

	tmplFS, err := fs.Sub(embedFS, "templates")
	if err != nil {
		return nil, nil, fmt.Errorf("sub fs: %w", err)
	}

	base, err := template.New("root").Funcs(templateFuncs()).ParseFS(tmplFS, "layouts/root.tmpl", "components/*.tmpl")
	if err != nil {
		return nil, nil, fmt.Errorf("base template: %w", err)
	}

	appPages := []page{
		{file: "pages/start.tmpl", layout: layoutLanding},
		{file: "pages/imprint.tmpl", layout: layoutLanding},
		{file: "pages/privacy.tmpl", layout: layoutLanding},
		{file: "pages/mission.tmpl", layout: layoutLanding},
		{file: "pages/offering.tmpl", layout: layoutLanding},
		{file: "pages/about.tmpl", layout: layoutLanding},
		{file: "pages/careers.tmpl", layout: layoutLanding},
		{file: "pages/not-found.tmpl", layout: layoutCenter},
		{file: "pages/error.tmpl", layout: layoutCenter},
	}

	tmpls := make(map[string]*template.Template, len(appPages))
	for _, p := range appPages {
		t, err := pageTemplate(tmplFS, base, p)
		if err != nil {
			return nil, nil, fmt.Errorf("page template %s: %w", p.file, err)
		}
		tmpls[p.file] = t
	}
	return base, tmpls, nil
}

func pageTemplate(fsys fs.FS, base *template.Template, p page) (*template.Template, error) {
	t := template.Must(base.Clone())

	patterns := []string{p.layout.File, p.file}
	if p.layout.Partials != "" {
		patterns = append(patterns, p.layout.Partials)
	}

	t, err := t.ParseFS(fsys, patterns...)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}

	if t.Lookup("page") == nil {
		return nil, fmt.Errorf("page block not defined: %s", p.file)
	}

	return t, nil
}
