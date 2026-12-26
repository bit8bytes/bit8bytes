// Package main is the CRM server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	htmlpkg "github.com/bit8bytes/x/html"
)

type application struct {
	logger  *slog.Logger
	options *options
	html    *htmlpkg.HTML
	handler handlers
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return nil
	}

	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "server":
		return runServer(args)
	case "version":
		fmt.Printf("%s\n", revision)
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: crm <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  server    start the web server")
	fmt.Fprintln(os.Stderr, "  version   print version and exit")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Run 'crm <command> -help' for command flags.")
}

func runServer(args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	options, err := parseServerOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("parse options: %w", err)
	}

	log := setupLogger(options.LogLevel.Level())

	db, err := setupDatabase(ctx, options.DSN)
	if err != nil {
		return fmt.Errorf("setup database: %w", err)
	}
	defer func() { _ = db.Close() }()

	cache, err := parseTemplates()
	if err != nil {
		return fmt.Errorf("load templates: %w", err)
	}

	html := htmlpkg.New(htmlpkg.Options{
		Logger: log,
		Block:  "root",
		Cache:  cache,
	})

	handler := setupHandler(db, html)

	app := &application{
		logger:  log,
		options: options,
		html:    html,
		handler: handler,
	}

	return app.serve(ctx)
}
