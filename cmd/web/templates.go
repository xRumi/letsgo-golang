package main

import (
	"html/template"
	"io/fs"
	"path/filepath"
	"time"

	"letsgo.rumi/internal/models"
	"letsgo.rumi/ui"
)

type templateData struct {
	TimeNow         time.Time
	Snippet         models.Snippet
	Snippets        []models.Snippet
	Form            any
	Flash           string
	IsAuthenticated bool
	CSRFToken       string
}

// humanDate() returns formated time.Time string.
func humanDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2 Jan 2006 at 15:04")
}

// Template functions.
var templateFunctions = template.FuncMap{
	"humanDate": humanDate,
}

// newTemplateCache() returns a map containing parsed templates for all the
// template pages.
func newTemplateCache() (map[string]*template.Template, error) {
	// Initializd a new map to act as the cache.
	cache := map[string]*template.Template{}

	// Get all filepaths that match the pattern
	pages, err := fs.Glob(ui.EmbedFiles, "html/pages/*.tmpl")
	if err != nil {
		return nil, err
	}

	subPages, err := fs.Glob(ui.EmbedFiles, "html/pages/*/*.tmpl")
	if err != nil {
		return nil, err
	}

	pages = append(pages, subPages...)

	for _, page := range pages {
		// Extract filename
		name, err := filepath.Rel("html/pages/", page)
		if err != nil {
			return nil, err
		}

		// Build template
		ts, err := buildTemplate(ui.EmbedFiles, page)
		if err != nil {
			return nil, err
		}

		// Add the template to the map
		cache[name] = ts
	}
	return cache, nil
}

// buildTemplate() returns a parsed template for a template page.
func buildTemplate(fs fs.FS, page string) (*template.Template, error) {
	// Parse base template.
	ts, err := template.New(page).Funcs(templateFunctions).ParseFS(fs, "html/base.tmpl")
	if err != nil {
		return nil, err
	}

	// Parse all the partial templates.
	ts, err = ts.ParseFS(fs, "html/partials/*.tmpl")
	if err != nil {
		return nil, err
	}

	// Parse page template.
	ts, err = ts.ParseFS(fs, page)
	if err != nil {
		return nil, err
	}

	return ts, err
}
