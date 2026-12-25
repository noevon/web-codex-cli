// Package web embeds only files that are intended to be public.
package web

import (
	"embed"
	"mime"
	"net/http"
)

//go:embed index.html css/*.css js/*.mjs assets/*.svg
var files embed.FS

// Handler serves the embedded client without depending on the working directory.
func Handler() http.Handler {
	// Windows MIME associations can be missing or differ from the browser's expectations.
	mime.AddExtensionType(".mjs", "text/javascript; charset=utf-8")
	mime.AddExtensionType(".svg", "image/svg+xml")
	return http.FileServer(http.FS(files))
}
