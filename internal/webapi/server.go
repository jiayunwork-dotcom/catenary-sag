// Package webapi 提供悬链线求解器的薄 HTTP 层：/api/sag、/api/profile、
// /api/tension 三个 POST 接口与静态前端。
//
// 所有非法输入与不收敛情况都以 JSON 错误体返回，绝不静默输出错误数值。
package webapi

import (
	"io/fs"
	"log"
	"net/http"
)

// Server 持有静态资源与路由。
type Server struct {
	webFS     fs.FS
	exampleFS fs.FS
	logger    *log.Logger
}

// NewServer 构造一个求解器服务器。
// webFS 提供 web/ 目录内容，exampleFS 提供 example/ 目录内容；
// embed.FS 与 fstest.MapFS 均可直接传入。
func NewServer(webFS, exampleFS fs.FS) *Server {
	return &Server{
		webFS:     webFS,
		exampleFS: exampleFS,
		logger:    log.New(log.Writer(), "catenary-sag: ", log.LstdFlags),
	}
}

// Handler 返回路由处理器。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/sag", s.onlyPost(s.handleSag))
	mux.HandleFunc("/api/profile", s.onlyPost(s.handleProfile))
	mux.HandleFunc("/api/tension", s.onlyPost(s.handleTension))
	mux.HandleFunc("/api/table", s.onlyPost(s.handleTable))
	mux.HandleFunc("/api/check", s.onlyPost(s.handleCheck))
	mux.HandleFunc("/api/example", s.onlyGet(s.handleExample))
	mux.HandleFunc("/api/version", s.onlyGet(s.handleVersion))
	mux.HandleFunc("/", s.handleRoot)
	return mux
}
