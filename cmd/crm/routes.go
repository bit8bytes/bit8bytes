package main

import (
	"net/http"
)

func (app *application) routes() http.Handler {
	antiCSRF := http.NewCrossOriginProtection()
	logRequest := newRequestLogger(app.logger)
	recoverPanic := newPanicRecoverer(app.logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/", app.getIndex)

	return withTrace(
		recoverPanic.handler(
			logRequest.handler(
				withSecurityHeaders(
					withMaxBodySize(
						antiCSRF.Handler(mux))))))
}
