package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	antiCSRF := http.NewCrossOriginProtection()
	logRequest := newRequestLogger(app.logger)
	recoverPanic := newPanicRecoverer(app.logger)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /clients", app.html.Handle(app.handler.client.GetList))
	mux.HandleFunc("POST /clients", app.html.Handle(app.handler.client.PostCreate))
	mux.HandleFunc("GET /clients/new", app.html.Handle(app.handler.client.GetNew))
	mux.HandleFunc("GET /clients/{id}", app.html.Handle(app.handler.client.GetEdit))
	mux.HandleFunc("POST /clients/{id}", app.html.Handle(app.handler.client.PostUpdate))
	mux.HandleFunc("POST /clients/{id}/delete", app.html.Handle(app.handler.client.PostDelete))

	mux.HandleFunc("GET /organizations", app.html.Handle(app.handler.organization.GetList))
	mux.HandleFunc("POST /organizations", app.html.Handle(app.handler.organization.PostCreate))
	mux.HandleFunc("GET /organizations/new", app.html.Handle(app.handler.organization.GetNew))
	mux.HandleFunc("GET /organizations/{id}", app.html.Handle(app.handler.organization.GetEdit))
	mux.HandleFunc("POST /organizations/{id}", app.html.Handle(app.handler.organization.PostUpdate))
	mux.HandleFunc("POST /organizations/{id}/delete", app.html.Handle(app.handler.organization.PostDelete))

	return withTrace(
		withNonce(
			recoverPanic.handler(
				logRequest.handler(
					withSecurityHeaders(
						withMaxBodySize(
							antiCSRF.Handler(mux)))))))
}
