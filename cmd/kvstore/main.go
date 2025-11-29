package main

import (
	"log"
	"net/http"

	"kvstore/server"
	"kvstore/storage"
)

func main() {
	db, err := storage.NewEngine("./data/kv.log")
	if err != nil {
		log.Fatal(err)
	}

	srv := server.NewServer(db)
	srv.RegisterRoutes()

	log.Println("KV Store running on :8080")
	http.ListenAndServe(":8080", nil)
}
