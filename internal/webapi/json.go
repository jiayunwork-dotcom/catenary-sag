package webapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type apiError struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error"`
}

func apiOK(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"ok":false,"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

func apiFail(w http.ResponseWriter, status int, err error) {
	if status < 400 {
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiError{Ok: false, Error: err.Error()})
}

func (s *Server) onlyPost(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			apiFail(w, http.StatusMethodNotAllowed,
				errors.New("method not allowed: "+r.Method+", want POST"))
			return
		}
		h(w, r)
	}
}

func (s *Server) onlyGet(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			apiFail(w, http.StatusMethodNotAllowed,
				errors.New("method not allowed: "+r.Method+", want GET"))
			return
		}
		h(w, r)
	}
}

func decodeJSON(r *http.Request, v any) error {
	if r.Body == nil {
		return errors.New("empty request body")
	}
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid JSON body: %v", err)
	}
	return nil
}
