package webapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// apiError 是统一的错误体结构：{ "ok": false, "error": "..." }。
type apiError struct {
	Ok    bool   `json:"ok"`
	Error string `json:"error"`
}

// apiOK 包装成功响应。
func apiOK(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"ok":false,"error":"failed to encode response"}`, http.StatusInternalServerError)
	}
}

// apiFail 写错误 JSON。status 默认 400。
func apiFail(w http.ResponseWriter, status int, err error) {
	if status < 400 {
		status = http.StatusBadRequest
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiError{Ok: false, Error: err.Error()})
}

// onlyPost 把 handler 限定为 POST，其他方法回 405。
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

// onlyGet 把 handler 限定为 GET，其他方法回 405。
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

// decodeJSON 把请求体解码到 v，返回明确错误。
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
