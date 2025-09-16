package main

import (
	"log"

	"github.com/VincentSamuelPaul/notesapi/api"
	"github.com/VincentSamuelPaul/notesapi/db"
)

func main() {
	store, err := db.NewPostgresStore()
	if err != nil {
		log.Fatal(err)
	}
	if err := store.Init(); err != nil {
		log.Fatal(err)
	}
	server := api.NewAPIServer(":8080", store)
	server.Run()
}
