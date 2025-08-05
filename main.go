package main

import (
	"log"
	"net/http"
)

func main() {
	// Serve static files (frontend)
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	// Upload handler
	http.HandleFunc("/upload", uploadHandler)

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
