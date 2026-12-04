package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (app *application) routes() *chi.Mux {
	r := chi.NewRouter()

	// Global middleware
	r.Use(
		middleware.RequestID,
		middleware.RealIP,
		secureHeaders,
		middleware.Logger,
		middleware.Recoverer,
		middleware.CleanPath,
		middleware.Timeout(60*time.Second),
	)

	// Custom error handlers
	r.NotFound(app.notFound)

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		app.clientError(w, http.StatusMethodNotAllowed)
	})

	// Static files
	r.Handle(
		"/static/*",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir(app.config.staticDir)),
		),
	)

	// Public routes
	r.Get("/snippets", app.snippetViewAll)

	// Routes requiring session management
	r.Group(func(r chi.Router) {
		r.Use(app.sessionManager.LoadAndSave)

		// Latest snippets
		r.Get("/", app.snippetViewLatest)
		r.Query("/latest", app.snippetViewLatest)

		// Snippet management
		r.Route("/snippet", func(r chi.Router) {
			r.Get("/create", app.snippetCreateForm)
			r.Post("/create", app.snippetCreatePost)

			r.Route("/view/{id}", func(r chi.Router) {
				r.Get("/", app.snippetView)
				r.Put("/", app.snippetUpdate)
				r.Delete("/", app.snippetDelete)
			})
		})
	})

	return r
}
