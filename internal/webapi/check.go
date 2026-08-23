package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
)

// checkRequest 是 /api/check 的请求体，与 /api/sag 相同参数。
type checkRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
}

// checkResponse 是 /api/check 的成功响应。
type checkResponse struct {
	Ok     bool             `json:"ok"`
	Checks *geom.CrossCheck `json:"checks"`
	Summary string          `json:"summary"`
}

// handleCheck 处理 POST /api/check：对给定算例执行交叉规则自查
// （H 加倍弧垂减半 / 档距加倍弧垂四倍 / 高差加大最低点偏向低端）。
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	var req checkRequest
	if err := decodeJSON(r, &req); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	cc, err := geom.CheckCrossRules(geom.Params{
		Span:       req.Span,
		HeightDiff: req.HeightDiff,
		Tension:    req.Tension,
		Weight:     req.Weight,
	})
	if err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	apiOK(w, http.StatusOK, checkResponse{
		Ok:      true,
		Checks:  cc,
		Summary: cc.CheckSummary(),
	})
}
