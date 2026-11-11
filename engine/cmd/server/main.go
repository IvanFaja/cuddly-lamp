package main

import (
	"fmt"
	"log"
	"net/http"

	"engine.cuddly-lamp.io"
	"engine.cuddly-lamp.io/auth"
	"engine.cuddly-lamp.io/auth/adapters"
	"engine.cuddly-lamp.io/auth/adapters/sqlite"
)

func main() {
	db, err := sqlite.LoadDb(fmt.Sprintf("file:%s?mode=memory&cache=shared", "auth"))
	if err != nil {
		log.Fatalf("error opening db: %v", err)
	}
	root_mux := http.NewServeMux()
	mux := http.NewServeMux()

	authHandler := auth.NewAuthHandler(adapters.NewSQlAdapter(db), adapters.NewBcryptHasher())
	authHandler.RegisterRoutes(mux)
	mux.HandleFunc("/", engine.NotFoundHandler)
	root_mux.Handle("/api/v1/", http.StripPrefix("/api/v1", mux))
	root_mux.HandleFunc("/", engine.NotFoundHandler)
	log.Println("Starting server on :8088...")
	if err := http.ListenAndServe(":8088", root_mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
