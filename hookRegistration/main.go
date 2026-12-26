package main

import (
	"log"
	"os"

	"github.com/thesahibnanda-max/agenticIntelligence/hookRegistration/package/app"
)

func main() {
	app, err := app.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
