package main

import (
	"embed"
	"modern-app-example/internal/app"

	"github.com/amatsagu/lumo"
)

//go:embed frontend
var embeddedFrontend embed.FS

func main() {
	lumo.EnableDebug()
	lumo.EnableStackOnWarns()

	app.NewApplication(embeddedFrontend).Run()
	lumo.Close()
}
