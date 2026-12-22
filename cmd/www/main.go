package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os/signal"
	"syscall"

	htmlpkg "github.com/bit8bytes/bit8bytes/internal/html"
)

type application struct {
	logger  *slog.Logger
	options *options
	html    *htmlpkg.HTML
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	options, err := parseServeOptions()
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("parse options: %w", err)
	}

	if options.Version {
		fmt.Printf("%s\n", revision)
		return nil
	}

	log := setupLogger(options.LogLevel.Level())

	base, cache, err := parseTemplates()
	if err != nil {
		return fmt.Errorf("load templates: %w", err)
	}

	htmlOptions := htmlpkg.Options{
		Logger:   log,
		Base:     base,
		Cache:    cache,
		Revision: revision,
	}
	html := htmlpkg.New(htmlOptions)

	app := &application{
		logger:  log,
		options: options,
		html:    html,
	}

	return app.serve(ctx)
}
