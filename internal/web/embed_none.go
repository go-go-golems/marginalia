//go:build !embed

// Package web has the built page. With the build tag "embed" it is inside the
// program. Without it, it is read from the disk, where go generate has put it.
package web

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

var PublicFS = disk()

// disk finds the folder beside this file, wherever the program is started.
func disk() fs.FS {
	_, here, _, _ := runtime.Caller(0)
	return os.DirFS(filepath.Join(filepath.Dir(here), "embed", "public"))
}
