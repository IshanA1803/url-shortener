package main

import (
	"fmt"
	"log"
	"net/http"

	"url-shortener/internal/handler"
	"url-shortener/internal/store"
)

func main() {
	s, err := store.NewFileStore("urls.json")
	if err != nil {
		log.Fatalf("could not initialize store: %v", err)
	}

	h := handler.New(s)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", h.Shorten)
	mux.HandleFunc("GET /{code}", h.Redirect)

	fmt.Println("Server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}