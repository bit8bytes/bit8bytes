// Package html provides an HTML renderer that centralises error handling for HTTP handlers.
//
// Standard http.HandlerFunc has no return value, which means every handler must write its own
// error response. This leads to duplicated logging, inconsistent status codes, and error
// rendering scattered across the codebase.
//
// This package introduces [httperr.HandlerFunc], a handler signature that returns *httperr.Error
// instead of writing errors directly. [HTML.Handle] wraps it into a standard http.HandlerFunc:
// on success the handler returns nil and the response is already written; on failure Handle
// logs the internal error and renders the configured error page.
//
// [HTML.Render] writes a named template from a pre-built cache into a buffer before writing
// to the response. Buffering ensures that a template execution failure cannot produce a partial
// response after headers have already been sent.
package html

import (
	"bytes"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/bit8bytes/x/httperr"
)

// Options configures an HTML renderer.
type Options struct {
	Logger        *slog.Logger
	Cache         map[string]*template.Template
	Block         string // template entry point name; defaults to "root"
	ErrorTemplate string // template name used to render error pages
}

// HTML renders HTML responses and adapts httperr.HandlerFunc into standard http.HandlerFunc.
type HTML struct {
	logger        *slog.Logger
	cache         map[string]*template.Template
	block         string
	errorTemplate string
}

// New returns an HTML renderer backed by the given options.
// Logger defaults to slog.Default() if nil.
func New(opts Options) *HTML {
	if opts.Block == "" {
		opts.Block = "root"
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &HTML{
		logger:        opts.Logger,
		cache:         opts.Cache,
		block:         opts.Block,
		errorTemplate: opts.ErrorTemplate,
	}
}

// Handle adapts an httperr.HandlerFunc into a standard http.HandlerFunc. When the handler
// returns a non-nil *httperr.Error, it logs the internal error and renders the error page.
// Returning an error instead of writing it directly keeps error rendering out of handler logic
// and ensures every error is logged and rendered consistently.
//
//	mux.Handle("GET /home", rnd.Handle(h.Home))
func (rnd *HTML) Handle(fn httperr.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			rnd.logger.ErrorContext(r.Context(), "handler error",
				slog.String("message", err.Message),
				slog.Any("err", err.Err),
			)
			if renderErr := rnd.Render(w, r, err.Code, rnd.errorTemplate, err); renderErr != nil {
				rnd.logger.ErrorContext(r.Context(),
					"render error page",
					slog.Any("err", renderErr.Err),
				)
				http.Error(w, err.Message, err.Code)
			}
		}
	})
}

// Render executes the named template into a buffer and writes it to w with the given status code.
// Buffering prevents a partial write if template execution fails after headers are sent.
//
//	func (h *Handler) Home(w http.ResponseWriter, r *http.Request) *httperr.Error {
//		return h.rnd.Render(w, r, http.StatusOK, "home.tmpl", nil)
//	}
func (rnd *HTML) Render(w http.ResponseWriter, _ *http.Request, status int, tmpl string, data any) *httperr.Error {
	t, ok := rnd.cache[tmpl]
	if !ok {
		return httperr.InternalServerError(fmt.Errorf("template not found: %s", tmpl))
	}

	buf := new(bytes.Buffer)
	if err := t.ExecuteTemplate(buf, rnd.block, data); err != nil {
		return httperr.InternalServerError(fmt.Errorf("render: %w", err))
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	if _, err := buf.WriteTo(w); err != nil {
		return httperr.InternalServerError(fmt.Errorf("render write: %w", err))
	}
	return nil
}
