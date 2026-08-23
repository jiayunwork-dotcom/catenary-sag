package webapi

import (
	"errors"
	"net/http"

	"catenary-sag/internal/geom"
	"catenary-sag/internal/tension"
)

// tensionRequest 是 /api/tension 的请求体：按目标索长反解张力，
// 可选温度伸长参数。
type tensionRequest struct {
	Span          float64 `json:"span"`
	HeightDiff    float64 `json:"height_diff"`
	Weight        float64 `json:"weight"`
	TargetLength  float64 `json:"target_length"`
	MaxIterations int     `json:"max_iterations,omitempty"`
	Tolerance     float64 `json:"tolerance,omitempty"`
	Alpha         float64 `json:"alpha,omitempty"`
	DT            float64 `json:"dt_degC,omitempty"`
}

// tensionResponse 是 /api/tension 的成功响应。
type tensionResponse struct {
	Ok       bool                 `json:"ok"`
	Solution *tension.SolveResult `json:"solution"`
	Thermal  *tension.ThermalInfo `json:"thermal,omitempty"`
}

// handleTension 处理 POST /api/tension：目标索长 → 反解水平张力。
// 目标索长不超过弦长或迭代不收敛时返回 400/422 错误 JSON。
func (s *Server) handleTension(w http.ResponseWriter, r *http.Request) {
	var req tensionRequest
	if err := decodeJSON(r, &req); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	if err := geom.ValidateAlpha(req.Alpha); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	res, err := tension.SolveTension(
		req.Span, req.Weight, req.HeightDiff, req.TargetLength,
		tension.SolveOptions{
			MaxIterations: req.MaxIterations,
			Tolerance:     req.Tolerance,
		})
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, tension.ErrNotConverged) {
			status = http.StatusUnprocessableEntity
		}
		apiFail(w, status, err)
		return
	}
	resp := tensionResponse{Ok: true, Solution: res}
	if tension.ThermalActive(req.Alpha, req.DT) {
		info := tension.ComputeThermal(res.Report.Len, req.Alpha, req.DT)
		resp.Thermal = &info
	}
	apiOK(w, http.StatusOK, resp)
}
