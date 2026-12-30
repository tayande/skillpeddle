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

// files keeps the pages and styles inside the program, so they are never missing on the server.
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

	server := http.Server{
		Addr:              ":" + port,
		Handler:           site,
		ReadHeaderTimeout: 5 * time.Second, // stops slow connections from staying open
	}

	log.Println("SkillPeddle is running on port", port)
	log.Fatal(server.ListenAndServe())
}
