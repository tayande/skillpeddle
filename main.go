// SkillPeddle turns a skill and the time a person has into a daily learning plan.
package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"time"

	"skillpeddle/internal/handlers"
)

// files holds the pages and styles inside the built program.
//
//go:embed templates static
var files embed.FS

func main() {
	site, err := handlers.New(files)
	if err != nil {
		log.Fatal(err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           site,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("SkillPeddle is running on port %s", port)
	log.Fatal(server.ListenAndServe())
}
