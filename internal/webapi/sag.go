package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
	"catenary-sag/internal/tension"
)

// sagRequest 是 /api/sag 的请求体。
type sagRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
}

// sagResponse 是 /api/sag 的成功响应。
type sagResponse struct {
	Ok     bool            `json:"ok"`
	Result *geom.SagReport `json:"result"`
}

// handleSag 处理 POST /api/sag：档距+张力+单位重量+高差 → 弧垂、索长、
// 最低点。非法输入返回 400 错误 JSON。
func (s *Server) handleSag(w http.ResponseWriter, r *http.Request) {
	var req sagRequest
	if err := decodeJSON(r, &req); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	cat, err := geom.NewCatenary(geom.Params{
		Span:       req.Span,
		HeightDiff: req.HeightDiff,
		Tension:    req.Tension,
		Weight:     req.Weight,
	})
	if err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	rep := geom.NewSagReport(cat)
	tension.BindSagLive(rep.Sag, rep.Len)
	apiOK(w, http.StatusOK, sagResponse{Ok: true, Result: rep})
}
