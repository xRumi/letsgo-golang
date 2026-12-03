package ui

import (
	"embed"
	"os"
)

//go:embed "static" "html"
var EmbedFiles embed.FS

// Normal FS for ui files for faster development.
var Files = os.DirFS("ui")
