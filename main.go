package main

import (
	"embed"
	"os"

	"github.com/timothyphi/go-template/cmd"
	"github.com/timothyphi/go-template/internal/handler"
)

//go:embed all:assets/templates
var templateFS embed.FS

//go:embed all:assets/static
var staticFS embed.FS

//go:embed all:database/queries
var queryFS embed.FS

func main() {
	handler.Init(templateFS, staticFS)

	if err := cmd.Execute(os.Args[1:], queryFS); err != nil {
		os.Exit(1)
	}
}
