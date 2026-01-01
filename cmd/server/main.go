package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/yatiac/go-panama-api/internal/handlers"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/chat", handlers.GetChatPhrase).Methods("GET")
	r.HandleFunc("/", handlers.GetRandomPhrase).Methods("GET")

	srv := &http.Server{
		Handler:      r,
		Addr:         "127.0.0.1:8000",
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
