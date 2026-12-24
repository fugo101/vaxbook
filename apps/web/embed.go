// Package web holds the built files of the web app.
package web

import (
	"embed"
	"io/fs"
)

// all: keeps dist/.gitkeep, so the package compiles in a checkout with no web
// build.
//
//go:embed all:dist
var dist embed.FS

// Files returns the web build, rooted at dist. Without a build it holds no
// index.html.
func Files() fs.FS {
	files, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a valid path
	}
	return files
}
