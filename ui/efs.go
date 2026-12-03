package ui

import (
	"embed"
	"os"
)

//go:embed "static" "html"
var EmbedFiles embed.FS
var Files = os.DirFS("ui")
