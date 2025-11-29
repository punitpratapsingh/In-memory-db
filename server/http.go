package server

import (
	"encoding/json"
	"net/http"
)

func (s *Server) handlePut(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	s.DB.Put(req.Key, req.Value)
	w.WriteHeader(204)
}

func (s *Server) handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	val, ok, _ := s.DB.Read(key)
	if !ok {
		http.Error(w, "not found", 404)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"key":   key,
		"value": string(val),
	})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	s.DB.Delete(key)
	w.WriteHeader(204)
}

func (s *Server) handleRange(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	res, _ := s.DB.Range(start, end)

	out := map[string]string{}
	for k, v := range res {
		out[k] = string(v)
	}
	json.NewEncoder(w).Encode(out)
}
