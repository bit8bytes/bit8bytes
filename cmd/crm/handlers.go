package main

import (
	"fmt"
	"net/http"
)

func (app *application) getIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, "CRM")
}
