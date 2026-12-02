package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func (app *application) serverError(w http.ResponseWriter, err error) {
	app.logger.Error(
		"internal server error",
		slog.String("error", err.Error()),
		slog.String("stack", string(debug.Stack())),
	)

	http.Error(
		w,
		http.StatusText(http.StatusInternalServerError),
		http.StatusInternalServerError,
	)
}

func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

func (app *application) badRequest(w http.ResponseWriter, err error) {
	app.logger.Warn(
		"bad request",
		slog.String("error", err.Error()),
	)

	app.clientError(w, http.StatusBadRequest)
}

func (app *application) render(w http.ResponseWriter, status int, page string, data *templateData) {
	cacheTemplate, ok := app.templateCache[page]

	if !ok {
		app.logger.Error("could not find the templtes to render", cacheTemplate.Name(), ok, page, "e")
		return
	}

	var buf bytes.Buffer

	err := cacheTemplate.ExecuteTemplate(&buf, "base", data)
	if err != nil {
		app.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	w.WriteHeader(status)

	written, err := io.Copy(w, &buf)
	if err != nil {
		app.logger.Error("cannot render buffer to html", "lines:", written, "page", page)
		return
	}
}
