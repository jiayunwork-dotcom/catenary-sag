package webapi

import (
	"errors"
	"io"
	"net/http"
)

// version 是服务版本号。
const version = "1.0.0"

// exampleResponse 是 /api/example 的成功响应。
type exampleResponse struct {
	Ok      bool   `json:"ok"`
	Name    string `json:"name,omitempty"`
	Content []byte `json:"-"`
}

// handleExample 处理 GET /api/example：返回预置算例 level-span.json
// 的原始内容，供前端“加载示例”使用。算例缺失时返回 404 错误 JSON。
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

// readExample 从 exampleFS 读取算例文件。
func (s *Server) readExample(name string) ([]byte, error) {
	f, err := s.exampleFS.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// handleVersion 处理 GET /api/version。
func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	apiOK(w, http.StatusOK, map[string]any{
		"ok":      true,
		"name":    "catenary-sag",
		"version": version,
	})
}
