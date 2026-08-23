package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
)

// profileRequest 是 /api/profile 的请求体，在参数之外允许指定采样点数。
type profileRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
	Points     int     `json:"points,omitempty"`
}

// profileResponse 是 /api/profile 的成功响应。
type profileResponse struct {
	Ok      bool           `json:"ok"`
	Profile *geom.Profile  `json:"profile"`
}

// handleProfile 处理 POST /api/profile：同样参数 → 沿档距 y(x) 采样点。
// 采样点必须来自悬链线闭式解，前端曲线据此绘制。
func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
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
	if req.Points < 2 {
		req.Points = geom.DefaultProfilePoints
	}
	prof := cat.BuildProfile(req.Points)
	apiOK(w, http.StatusOK, profileResponse{Ok: true, Profile: &prof})
}
