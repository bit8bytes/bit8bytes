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
}

// main entry point of the app.
func main() {
	// run is called to allow calling defer inside run() to gracefully stop the app.
	if err := run(); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return nil
	}

	// The first argument is the command, the rest are flags for that command.
	// This allows us to have different flags for different commands.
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
	fmt.Fprintln(os.Stderr, "usage: www <command> [flags]")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  server    start the web server")
	fmt.Fprintln(os.Stderr, "  version   print version and exit")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Run 'www <command> -help' for command flags.")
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

	_, cache, err := parseTemplates()
	if err != nil {
		return fmt.Errorf("load templates: %w", err)
	}

	htmlOptions := htmlpkg.Options{
		Logger: log,
		Block:  "root",
		Cache:  cache,
	}
	html := htmlpkg.New(htmlOptions)

	app := &application{
		logger:  log,
		options: options,
		html:    html,
	}

	return app.serve(ctx)
}
