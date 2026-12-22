// Package trace provides helpers for propagating a trace ID through context.Context.
//
// A trace ID is a string attached to a request at its entry point, typically a UUID
// or the value of an incoming X-Request-ID header. It is carried through every layer
// of the application so that all log lines for a single request share the same identifier.
//
// Use [NewContext] to attach an ID at the boundary (middleware or main handler) and [From]
// to retrieve it downstream for logging or forwarding in outbound headers.
package trace

import "context"

type contextKey string

const key contextKey = "trace_id"

// NewContext returns a copy of ctx with id stored as the trace ID.
// Callers should generate id before the first handler runs, typically as a
// UUID or the value of an incoming X-Trace-ID / X-Request-ID header.
func NewContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key, id)
}

// From returns the trace ID stored in ctx, or an empty string if none was set.
func From(ctx context.Context) string {
	v, _ := ctx.Value(key).(string)
	return v
}
