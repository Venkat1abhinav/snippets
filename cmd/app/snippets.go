package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Venkat1abhinav/codebox/internal/models"
	"github.com/Venkat1abhinav/codebox/internal/validator"
	"github.com/go-chi/chi/v5"
)

type SnippetFormInput struct {
	Title               string `form:"title"`
	Content             string `form:"content"`
	Expires             int    `form:"expires"`
	validator.Validator `form:"-"`
}

func (app *application) snippetCreatePost(
	w http.ResponseWriter,
	r *http.Request,
) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var input SnippetFormInput

	err := app.decodePostForm(r, &input)
	if err != nil {
		app.badRequest(w, err)
		return
	}

	input.CheckFields(
		input.NonBlank(
			input.Title,
		),
		"title",
		"This field cannot be blank",
	)
	input.CheckFields(
		input.MaxChars(
			input.Title,
			100,
		),
		"title",
		"This field must be less than 100 char",
	)
	input.CheckFields(
		input.NonBlank(
			input.Content,
		),
		"content",
		"Content must not be blank",
	)
	input.CheckFields(
		input.PermittedInt(
			input.Expires,
			1, 7, 365,
		),
		"expires",
		"This field must be in given range",
	)

	if !input.Valid() {
		app.logger.Warn("these messages should re resolved", "errors", input.FieldErrors)
		data := app.newTemplate(r)

		data.Form = input

		app.render(w, http.StatusUnprocessableEntity, "form.tmpl.html", data)

		return
	}

	id, err := app.snippets.Insert(
		r.Context(),
		input.Title,
		input.Content,
		input.Expires,
	)
	if err != nil {
		app.serverError(w, err)
		return
	}

	app.sessionManager.Put(r.Context(), "flash", "Snippet has been created successfully")

	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}

func (app *application) snippetCreateForm(
	w http.ResponseWriter,
	r *http.Request,
) {
	data := app.newTemplate(r)

	data.Form = SnippetFormInput{
		Expires: 365,
	}

	app.render(w, http.StatusOK, "form.tmpl.html", data)
}

func (app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		app.badRequest(w, err)
		return
	}

	if id < 1 {
		app.badRequest(w, errors.New("id must not be 0"))
		return
	}

	snippet, err := app.snippets.Get(r.Context(), id)

	if errors.Is(err, models.ErrNoRecord) {
		app.notFound(w, r)
		app.logger.Info("not available request", "id", id, "path", r.URL.Path, "method", r.Method)
		return
	}
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplate(r)
	data.Snippet = snippet

	app.render(w, http.StatusOK, "view.tmpl.html", data)
}

func (app *application) snippetViewLatest(w http.ResponseWriter, r *http.Request) {
	sort := r.URL.Query().Get("sort")

	if sort == "" {
		sort = "created"
	}

	snippets, err := app.snippets.Latest(r.Context(), sort)
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplate(r)
	data.Snippets = snippets

	app.render(w, http.StatusOK, "home.tmpl.html", data)

	app.logger.Info("snippets displayed", "path", r.URL.Path, "method", r.Method, "status", http.StatusOK)
}

func (app *application) snippetViewAll(w http.ResponseWriter, r *http.Request) {
	snippets, err := app.snippets.All(r.Context())
	if err != nil {
		app.serverError(w, err)
		return
	}

	data := app.newTemplate(r)
	data.Snippets = snippets

	app.render(w, http.StatusOK, "views.tmpl.html", data)
}

func (app *application) snippetDelete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		app.badRequest(w, err)
		return
	}

	if id < 1 {
		app.badRequest(w, errors.New("id must not be 0"))
		return
	}

	err = app.snippets.Delete(r.Context(), id)
	if errors.Is(err, models.ErrNoRecord) {
		app.logger.Warn("could not find the snippet", "error", err, "path", r.URL.Path, "method", r.Method)
		app.notFound(w, r)
		return
	}
	if err != nil {
		app.serverError(w, err)
		return
	}
}

func (app *application) snippetUpdate(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		app.badRequest(w, err)
		return
	}

	if id < 1 {
		app.badRequest(w, errors.New("id must not be 0"))
		return
	}

	var input SnippetFormInput

	if err = json.UnmarshalRead(
		r.Body,
		&input,
		json.RejectUnknownMembers(true),
	); err != nil {
		app.logger.Error("error while unmarshalling", "error", err.Error())
		app.badRequest(w, err)
		return
	}

	err = app.snippets.Update(
		r.Context(),
		input.Title,
		input.Content,
		input.Expires,
		id,
	)

	if errors.Is(err, models.ErrNoRecord) {
		app.logger.Warn("could not find the snippet", "error", err, "path", r.URL.Path, "method", r.Method)
		app.notFound(w, r)
		return
	}

	if err != nil {
		app.serverError(w, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/snippet/view/%d", id), http.StatusSeeOther)
}
