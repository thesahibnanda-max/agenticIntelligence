package main

import (
	"log"

	"github.com/thesahibnanda-max/agenticIntelligence/externalFacingServer/package/app"
)

func main() {
	app, err := app.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
