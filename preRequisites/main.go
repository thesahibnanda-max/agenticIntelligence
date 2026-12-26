package main

import (
	"context"
	"log"

	"github.com/thesahibnanda-max/agenticIntelligence/preRequisites/package/app"
)

func main() {
	app, err := app.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
