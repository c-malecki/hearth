// Package webui embeds the built web app (web/, built into dist/app by `make web`) in the binary,
// so Hearth ships as one file.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files is the built web app, or nil if it hasn't been built.
func Files() fs.FS {
	sub, err := fs.Sub(dist, "dist/app")
	if err != nil {
		return nil
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
