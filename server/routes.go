package server

import (
	"encoding/json"
	"net/http"

	"kvstore/storage"
	"kvstore/types"
)

type Server struct {
	DB *storage.Engine
}

func NewServer(db *storage.Engine) *Server {
	return &Server{DB: db}
}

func (s *Server) RegisterRoutes() {
	http.HandleFunc("/put", s.handlePut)
	http.HandleFunc("/get", s.handleGet)
	http.HandleFunc("/delete", s.handleDelete)
	http.HandleFunc("/range", s.handleRange)
}
