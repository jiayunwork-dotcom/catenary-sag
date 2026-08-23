package webapi

import (
	"errors"
	"io"
	"net/http"
	"strings"
)

// handleRoot 处理 “/”：服务 web/ 静态资源（index.html、app.js、
// style.css）。路径穿越一律 404。
func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		apiFail(w, http.StatusMethodNotAllowed,
			errors.New("method not allowed: "+r.Method+", want GET"))
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	if strings.Contains(name, "..") {
		apiFail(w, http.StatusNotFound, errors.New("not found"))
		return
	}
	data, err := s.readWeb(name)
	if err != nil {
		apiFail(w, http.StatusNotFound, errors.New("not found: "+name))
		return
	}
	w.Header().Set("Content-Type", contentType(name))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		if _, err := w.Write(data); err != nil {
			s.logger.Printf("write static: %v", err)
		}
	}
}

// readWeb 从 webFS 读取静态资源。
func (s *Server) readWeb(name string) ([]byte, error) {
	f, err := s.webFS.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// contentType 按扩展名返回静态资源 MIME 类型。
func contentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
