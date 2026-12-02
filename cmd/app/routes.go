package main

import (
	"net/http"

	"github.com/Venkat1abhinav/codebox/middleware"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", app.snippetViewLatest)

	mux.HandleFunc("GET /snippet/create", app.snippetCreateForm)
	mux.HandleFunc("POST /snippet/create", app.snippetCreatePost)

	mux.HandleFunc("GET /snippets", app.snippetViewAll)
	mux.HandleFunc("GET /snippet/view/{id}", app.snippetView)

	mux.HandleFunc("PUT /snippet/view/{id}", app.snippetUpdate)
	mux.HandleFunc("DELETE /snippet/view/{id}", app.snippetDelete)

	mux.Handle("GET /static/",
		http.StripPrefix(
			"/static",
			http.FileServer(
				http.Dir(app.config.staticDir),
			),
		))

	standard := middleware.New(app.httpNotFound, app.recoverPanic, app.requestLoggging, middleware.SecureHeaders).Then(mux)

	return standard
}

//push = append(x, value)
//top = stack[len(stack) - 1]
//pop = stack[:len(stack)- 1]
//isempty = len(stack) == 0
//push = append(x, value)
//top = stack[len(stack) - 1]
//pop = stack[:len(stack)- 1]
//isempty = len(stack) == 0
