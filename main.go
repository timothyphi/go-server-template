package main

import (
	"embed"
	"log"
	"os"

	"github.com/timothyphi/go-template/cmd"
	"github.com/timothyphi/go-template/internal/handler"
)

//go:embed all:browser/templates
var templateFS embed.FS

//go:embed all:browser/static
var staticFS embed.FS

//go:embed all:database/queries
var queryFS embed.FS

func main() {
	handler.Init(templateFS, staticFS)

	if err := cmd.Execute(os.Args[1:], queryFS); err != nil {
		log.Fatal("ERROR: " + err.Error() + "\n")
		os.Exit(1)
	}
}
