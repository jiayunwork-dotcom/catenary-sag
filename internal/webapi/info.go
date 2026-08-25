package webapi

import "net/http"

type endpointDoc struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Doc    string `json:"doc"`
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	apiOK(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	apiOK(w, http.StatusOK, map[string]any{
		"name":    "catenary-sag",
		"version": "1.0.0",
		"routes": []string{
			"/api/sag", "/api/profile", "/api/tension",
			"/api/table", "/api/check", "/api/example",
			"/api/version", "/api/health", "/api/info", "/api/endpoints",
		},
	})
}

func (s *Server) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	apiOK(w, http.StatusOK, []endpointDoc{
		{Method: "POST", Path: "/api/sag", Doc: "弧垂/索长/最低点"},
		{Method: "POST", Path: "/api/profile", Doc: "沿档 y(x) 采样"},
		{Method: "POST", Path: "/api/tension", Doc: "按索长反解张力"},
		{Method: "POST", Path: "/api/table", Doc: "张力扫描表"},
		{Method: "POST", Path: "/api/check", Doc: "交叉规则自查"},
		{Method: "GET", Path: "/api/example", Doc: "预置算例"},
		{Method: "GET", Path: "/api/health", Doc: "健康检查"},
		{Method: "GET", Path: "/api/info", Doc: "服务信息"},
		{Method: "GET", Path: "/api/endpoints", Doc: "路由列表"},
	})
}
