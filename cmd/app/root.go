package main

// func (app *application) root(w http.ResponseWriter, r *http.Request) {
// 	if r.URL.Path != "/" {
// 		app.notFound(w, r)
// 		return
// 	}

// 	files := []string{
// 		"./web/html/base.tmpl.html",
// 		"./web/html/pages/home.tmpl.html",
// 		"./web/html/partials/nav.tmpl.html",
// 	}
// 	ts, err := template.ParseFiles(files...)
// 	if err != nil {
// 		app.serverError(w, err)
// 		return
// 	}

// 	if err = ts.ExecuteTemplate(w, "base", nil); err != nil {
// 		app.serverError(w, err)
// 		return
// 	}
// 	app.logger.Info("request completed", "path", r.URL.Path, "method", r.Method, "status", http.StatusOK)
// }
