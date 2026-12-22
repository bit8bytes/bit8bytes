// Package tokens provides utilities for generating and hashing secure random tokens.
//
// Tokens are used for session identifiers, password reset links, API keys, and other
// values that must be unguessable. Each token is filled from crypto/rand, which is
// suitable for security-sensitive use cases.
//
// Use [New] to generate a token of any byte length, [Token.String] to encode it as
// base64url for use in URLs or cookies, and [Hash] to store a SHA-256 digest of the
// plaintext token so the raw value is never persisted.
package tokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"io"
)

// Token is a slice of cryptographically random bytes.
type Token []byte

// New returns a cryptographically secure random Token of n bytes.
func New(size int) Token {
	t := make(Token, size)
	_, _ = io.ReadFull(rand.Reader, t)
	return t
}

// String returns the token base64 URL-encoded without padding.
func (t Token) String() string {
	return base64.RawURLEncoding.EncodeToString(t)
}

// Hex returns the token as a lowercase hexadecimal string.
func (t Token) Hex() string {
	return hex.EncodeToString(t)
}

// Hash returns the SHA-256 hash of a plaintext token string (e.g. read back from a cookie).
func Hash(plaintext string) []byte {
	sum := sha256.Sum256([]byte(plaintext))
	return sum[:]
}
