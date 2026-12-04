package main

import (
	"html/template"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Venkat1abhinav/codebox/internal/models"
)

type templateData struct {
	CurrentTime  int
	Snippet      *models.Snippet
	Snippets     []*models.Snippet
	TemplateFucs template.FuncMap
	Form         any
	Flash        string
	Params
}

type Params struct {
	Sort string
}

var functions = template.FuncMap{
	"humanDate": humanDate,
}

func newTemplates() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	pages, err := filepath.Glob("./web/html/pages/*.html")
	if err != nil {
		return nil, err
	}

	for _, page := range pages {
		name := filepath.Base(page)

		ts, err := template.New(name).Funcs(functions).ParseFiles("./web/html/base.tmpl.html")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseGlob("./web/html/partials/*.html")
		if err != nil {
			return nil, err
		}

		ts, err = ts.ParseFiles(page)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}

func (app *application) newTemplate(r *http.Request) *templateData {
	return &templateData{
		CurrentTime: time.Now().Year(),
		Flash:       app.sessionManager.PopString(r.Context(), "flash"),
	}
}

func humanDate(time time.Time) string {
	return time.Format("02 jan 2006 at 15:30")
}
