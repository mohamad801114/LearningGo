package main

import (
	"net/http"
)

func (app *application) render(w http.ResponseWriter, filename string, data *data) {
	if app.tp == nil {
		http.Error(w, "tp is not seted", http.StatusInternalServerError)
	}
	app.tp.Render(w, filename, data)
}
