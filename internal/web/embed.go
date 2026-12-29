//go:build embed

// Package web has the built page. With the build tag "embed" it is inside the
// program. Without it, it is read from the disk, where go generate has put it.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:embed/public
var files embed.FS

var PublicFS = sub()

func sub() fs.FS {
	f, err := fs.Sub(files, "embed/public")
	if err != nil {
		panic(err) // the name above is wrong
	}
	return f
}
