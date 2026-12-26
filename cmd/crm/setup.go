package main

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"log/slog"
	"path/filepath"

	"github.com/bit8bytes/bit8bytes/internal/client"
	"github.com/bit8bytes/bit8bytes/internal/crm"
	"github.com/bit8bytes/bit8bytes/internal/database"
	"github.com/bit8bytes/bit8bytes/internal/organization"
	htmlpkg "github.com/bit8bytes/x/html"
)

//go:embed templates
var embedFS embed.FS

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

type layout struct {
	File     string
	Partials string
}

type page struct {
	file   string
	layout layout
}

func parseTemplates() (map[string]*template.Template, error) {
	layoutApp := layout{File: "layouts/app.tmpl", Partials: "partials/*.tmpl"}

	tmplFS, err := fs.Sub(embedFS, "templates")
	if err != nil {
		return nil, fmt.Errorf("sub fs: %w", err)
	}

	base, err := template.New("root").ParseFS(tmplFS, "layouts/root.tmpl", "components/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("base template: %w", err)
	}

	appPages := []page{
		{file: "pages/clients.tmpl", layout: layoutApp},
		{file: "pages/clients_new.tmpl", layout: layoutApp},
		{file: "pages/clients_edit.tmpl", layout: layoutApp},
		{file: "pages/organizations.tmpl", layout: layoutApp},
		{file: "pages/organizations_new.tmpl", layout: layoutApp},
		{file: "pages/organizations_edit.tmpl", layout: layoutApp},
	}

	cache := make(map[string]*template.Template, len(appPages))
	for _, p := range appPages {
		t, err := pageTemplate(tmplFS, base, p)
		if err != nil {
			return nil, fmt.Errorf("page template %s: %w", p.file, err)
		}
		cache[p.file] = t
	}
	return cache, nil
}

func setupDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := database.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if _, err := database.Up(ctx, db, crm.Migrations); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	if err := client.SeedStages(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed stages: %w", err)
	}

	return db, nil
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

func setupHandler(db *sql.DB, html *htmlpkg.HTML) handlers {
	clientRepo := client.NewRepo(db)
	stagesRepo := client.NewStagesRepo(db)
	orgRepo := organization.NewRepo(db)

	clientSvc := client.NewService(clientRepo, stagesRepo)
	orgSvc := organization.NewService(orgRepo)

	return handlers{
		client: &clientHandlers{
			client:       clientSvc,
			organization: orgSvc,
			html:         html,
		},
		organization: &organizationHandlers{
			organization: orgSvc,
			html:         html,
		},
	}
}
