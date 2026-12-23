package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"log/slog"
	"path/filepath"

	"github.com/bit8bytes/bit8bytes/internal/templates"
	"github.com/bit8bytes/bit8bytes/internal/templates/layouts"
)

type page struct {
	file   string
	layout layouts.Layout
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
	base, err := template.New("root").Funcs(templateFuncs()).ParseFS(templates.EmbedFS, "layouts/root.tmpl", "components/*.tmpl")
	if err != nil {
		return nil, nil, fmt.Errorf("base template: %w", err)
	}

	appPages := []page{
		{file: "pages/landing.tmpl", layout: layouts.Landing},
		{file: "pages/imprint.tmpl", layout: layouts.Landing},
		{file: "pages/privacy.tmpl", layout: layouts.Landing},
		{file: "pages/product.tmpl", layout: layouts.Landing},
		{file: "pages/operating-models.tmpl", layout: layouts.Landing},
		{file: "pages/faq.tmpl", layout: layouts.Landing},
		{file: "pages/about.tmpl", layout: layouts.Landing},
		{file: "pages/not-found.tmpl", layout: layouts.Center},
		{file: "pages/error.tmpl", layout: layouts.Center},
	}

	tmpls := make(map[string]*template.Template, len(appPages))
	for _, p := range appPages {
		t, err := pageTemplate(templates.EmbedFS, base, p)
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
