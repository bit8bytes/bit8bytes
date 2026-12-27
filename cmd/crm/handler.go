package main

import (
	"net/http"

	"github.com/bit8bytes/bit8bytes/internal/client"
	"github.com/bit8bytes/bit8bytes/internal/organization"
	htmlpkg "github.com/bit8bytes/x/html"
	"github.com/bit8bytes/x/nonce"
)

type handlers struct {
	client       *clientHandlers
	organization *organizationHandlers
}

type clientHandlers struct {
	client       *client.Service
	organization *organization.Service
	html         *htmlpkg.HTML
}

type organizationHandlers struct {
	organization *organization.Service
	html         *htmlpkg.HTML
}

type baseData struct {
	Nonce nonce.Nonce
}

func newBaseTemplateData(r *http.Request) baseData {
	return baseData{
		Nonce: nonce.From(r.Context()),
	}
}
