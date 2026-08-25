package webapi

import (
	"errors"
	"io"
	"net/http"
)

const version = "1.0.0"

type exampleResponse struct {
	Ok      bool   `json:"ok"`
	Name    string `json:"name,omitempty"`
	Content []byte `json:"-"`
}

func (s *Server) handleExample(w http.ResponseWriter, r *http.Request) {
	data, err := s.readExample("level-span.json")
	if err != nil {
		apiFail(w, http.StatusNotFound, errors.New("example level-span.json not found"))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if _, err := w.Write(data); err != nil {
		s.logger.Printf("write example: %v", err)
	}
}

func (s *Server) readExample(name string) ([]byte, error) {
	f, err := s.exampleFS.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	apiOK(w, http.StatusOK, map[string]any{
		"ok":      true,
		"name":    "catenary-sag",
		"version": version,
	})
}
