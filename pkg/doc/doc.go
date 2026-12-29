// Package doc has the help pages: marginalia help.
package doc

import (
	"embed"

	"github.com/go-go-golems/glazed/pkg/help"
)

//go:embed *.md
var docs embed.FS

func AddDocToHelpSystem(h *help.HelpSystem) error { return h.LoadSectionsFromFS(docs, ".") }
