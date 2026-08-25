package webapi

import (
	"io/fs"
	"log"
	"net/http"
)

type Server struct {
	webFS     fs.FS
	exampleFS fs.FS
	logger    *log.Logger
}

func NewServer(webFS, exampleFS fs.FS) *Server {
	return &Server{
		webFS:     webFS,
		exampleFS: exampleFS,
		logger:    log.New(log.Writer(), "catenary-sag: ", log.LstdFlags),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/sag", s.onlyPost(s.handleSag))
	mux.HandleFunc("/api/profile", s.onlyPost(s.handleProfile))
	mux.HandleFunc("/api/tension", s.onlyPost(s.handleTension))
	mux.HandleFunc("/api/table", s.onlyPost(s.handleTable))
	mux.HandleFunc("/api/check", s.onlyPost(s.handleCheck))
	mux.HandleFunc("/api/example", s.onlyGet(s.handleExample))
	mux.HandleFunc("/api/version", s.onlyGet(s.handleVersion))
	mux.HandleFunc("/api/health", s.onlyGet(s.handleHealth))
	mux.HandleFunc("/api/info", s.onlyGet(s.handleInfo))
	mux.HandleFunc("/api/endpoints", s.onlyGet(s.handleEndpoints))
	mux.HandleFunc("/", s.handleRoot)
	return mux
}
