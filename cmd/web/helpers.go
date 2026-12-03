package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-playground/form/v4"
	"github.com/justinas/nosurf"
	"letsgo.rumi/ui"
)

// serverError() logs the error and sends Internal Server Error to the client.
func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)
	app.logger.Error(err.Error(), "method", method, "uri", uri)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

// clientError() sends stats error code response to the client.
func (app *application) clientError(w http.ResponseWriter, status int) {
	http.Error(w, http.StatusText(status), status)
}

// render() renders a page template.
func (app *application) render(w http.ResponseWriter, r *http.Request, status int, page string, data templateData) {
	ts, ok := app.templateCache[page]
	if !ok {
		err := fmt.Errorf("the template %s does not exist", page)
		app.serverError(w, r, err)
		return
	}

	// If Dev mode is active, do not use cache or embed files.
	if app.options.devMode {
		newTs, err := buildTemplate(ui.Files, "html/pages/"+page)
		if err != nil {
			app.serverError(w, r, err)
			return
		}
		ts = newTs
	}

	// Initialize a new buffer.
	buf := new(bytes.Buffer)

	err := ts.ExecuteTemplate(buf, "base", data)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	// Write HTTP status code.
	w.WriteHeader(status)

	// Write contents of buffer.
	buf.WriteTo(w)
}

// newTemplateData() returns default templateData structure.
func (app *application) newTemplateData(r *http.Request) templateData {
	return templateData{
		TimeNow:         time.Now(),
		Flash:           app.sessionManager.PopString(r.Context(), "flash"),
		IsAuthenticated: app.isAuthenticated(r),
		CSRFToken:       nosurf.Token(r),
	}
}

// getEnv() returns environment variable if exist otherwise fallback string.
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// decodePostForm() decodes form data, panics on InvalidDecoderError because it
// is server related.
func (app *application) decodePostForm(r *http.Request, dst any) error {
	err := r.ParseForm()
	if err != nil {
		return err
	}
	err = app.formDecoder.Decode(dst, r.PostForm)
	if err != nil {
		if _, ok := errors.AsType[*form.InvalidDecoderError](err); ok {
			panic(err)
		}
		return err
	}
	return nil
}

// formError() renders the page with specified form data.
func (app *application) formError(w http.ResponseWriter, r *http.Request, page string, form any) {
	data := app.newTemplateData(r)
	data.Form = form
	app.render(w, r, http.StatusUnprocessableEntity, page, data)
}

// isAuthenticated() returns if the user is authenticated or not.
func (app *application) isAuthenticated(r *http.Request) bool {
	isAuthenticated, ok := r.Context().Value(isAuthenticatedContextKey).(bool)
	if !ok {
		return false
	}
	return isAuthenticated
}

type applicationOptions struct {
	addr         string
	databaseUrl  string
	devMode      bool
	cookieSecure bool
}

func (o *applicationOptions) populate() {
	// Get configs.
	o.addr = getEnv("WEB_ADDR", ":4000")
	o.databaseUrl = getEnv("WEB_DATABASE_URL", "root:very-hard-password@/mydb?parseTime=true")
	o.devMode = getEnv("WEB_DEV_MODE", "true") == "true"
	o.cookieSecure = getEnv("WEB_COOKIE_SECURE", "false") == "true"
}
