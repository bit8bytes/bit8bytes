package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

type application struct {
	logger  *slog.Logger
	options *options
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

	app := &application{
		logger:  log,
		options: options,
	}

	return app.serve(ctx)
}

// buildDSN validates dsn, converts it to a file: URI if needed, and appends
// per-connection PRAGMA query parameters suited for the CRM.
// Only ":memory:" and "file:"-prefixed DSNs are accepted.
func buildDSN(dsn string) (string, error) {
	if dsn != ":memory:" && !strings.HasPrefix(dsn, "file:") {
		return "", fmt.Errorf("sqlite DSN must be ':memory:' or start with 'file:', got %q", dsn)
	}

	base := dsn
	if dsn == ":memory:" {
		base = "file::memory:"
	}

	params := url.Values{}
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "foreign_keys(ON)")
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "cell_size_check(ON)")
	params.Add("_pragma", "trusted_schema(OFF)")
	params.Add("_pragma", "secure_delete(FAST)")
	params.Add("_pragma", "synchronous(NORMAL)")

	return base + "?" + params.Encode(), nil
}
