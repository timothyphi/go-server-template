package handler

import (
	"html/template"
	"io/fs"
	"net/http"
)

var templates *template.Template
var staticFiles http.FileSystem

// Init must be called once at startup (from main) with the embedded
// template and static filesystems.
func Init(tmplFS fs.FS, staticFS fs.FS) {
	var err error

	templates, err = template.ParseFS(
		tmplFS,
		"browser/templates/*.html",
		"browser/templates/pages/*.html",
		"browser/templates/partials/*.html",
	)
	if err != nil {
		panic("handler: failed to parse templates: " + err.Error())
	}

	sub, err := fs.Sub(staticFS, "browser/static")
	if err != nil {
		panic("handler: could not sub staticFS: " + err.Error())
	}
	staticFiles = http.FS(sub)
}
