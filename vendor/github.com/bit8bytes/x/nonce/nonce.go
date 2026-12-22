// Package nonce provides per-request CSP nonce propagation through context.Context.
//
// A Content Security Policy nonce is a random value generated for each request and
// injected into every trusted script and style tag. The browser rejects inline scripts
// that do not carry the matching nonce, which prevents XSS attacks even if an attacker
// can inject HTML.
//
// Use [NewContext] to store a nonce at the start of a request and [From] to retrieve
// it in templates or middleware that sets the Content-Security-Policy header.
package nonce

import "context"

type contextKey string

const key contextKey = "nonce_id"

// NewContext returns a new context with the given trace ID stored.
func NewContext(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, key, id)
}

// From returns the trace ID stored in ctx, or an empty string if none.
func From(ctx context.Context) Nonce {
	v, _ := ctx.Value(key).(string)
	return Nonce(v)
}

// Nonce is a per-request random value used as a CSP nonce.
type Nonce string

func (n Nonce) String() string {
	return string(n)
}
