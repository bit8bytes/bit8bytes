package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/bit8bytes/x/nonce"
	"github.com/bit8bytes/x/tokens"
	"github.com/bit8bytes/x/trace"
)

func withTrace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := trace.NewContext(r.Context(), tokens.New(8).Hex())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withNonce(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := nonce.NewContext(r.Context(), tokens.New(16).Hex())
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type requestLogger struct {
	logger *slog.Logger
}

func newRequestLogger(logger *slog.Logger) *requestLogger {
	return &requestLogger{logger: logger}
}

func (rl *requestLogger) handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rl.logger.InfoContext(r.Context(), "request",
			slog.String("addr", r.RemoteAddr),
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Any("queries", r.URL.Query()),
		)
		next.ServeHTTP(w, r)
	})
}

type panicRecoverer struct {
	logger *slog.Logger
}

func newPanicRecoverer(logger *slog.Logger) *panicRecoverer {
	return &panicRecoverer{logger: logger}
}

// recoverPanic catches any panics that occur in downstream handlers, closes the
// connection to prevent the client from hanging on a half-written response.
func (pr *panicRecoverer) handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				stack := debug.Stack()

				var panicErr error
				switch v := err.(type) {
				case error:
					panicErr = v
				case string:
					panicErr = errors.New(v)
				default:
					panicErr = fmt.Errorf("panic: %v", err)
				}

				traceID := trace.From(r.Context())

				pr.logger.Error("recover from panic",
					slog.String("type", "panic"),
					slog.String("error", panicErr.Error()),
					slog.String("type", fmt.Sprintf("%T", err)),
					slog.String("stack", string(stack)),
					slog.String("method", r.Method),
					slog.String("url", r.URL.String()),
					slog.String("trace_id", traceID),
					slog.String("remote_addr", r.RemoteAddr),
					slog.String("user_agent", r.UserAgent()),
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// withMaxBodySize caps the request body at 32 MiB to prevent memory exhaustion
// from oversized form submissions or request bodies.
func withMaxBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 32<<20)
		next.ServeHTTP(w, r)
	})
}

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "0")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000;")

		n := nonce.From(r.Context())
		w.Header().Set("Content-Security-Policy", fmt.Sprintf(
			"default-src 'none'; "+
				"script-src 'nonce-%s'; "+
				"style-src 'nonce-%s'; "+
				"img-src 'self' data:; "+
				"form-action 'self'; "+
				"frame-ancestors 'none'; "+
				"base-uri 'self';",
			n, n,
		))
		next.ServeHTTP(w, r)
	})
}
