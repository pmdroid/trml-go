package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// Assets returns the built SPA filesystem rooted at dist/, ready to hand to
// http.FileServer(http.FS(web.Assets())). The dist/ directory is produced by
// `cd web && bun run build` and must be committed to the repo so plain
// `go build` works without Node/bun installed.
func Assets() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		// Programming error: should never happen if //go:embed found the dir.
		panic(err)
	}
	return sub
}
