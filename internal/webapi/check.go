package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
)

type checkRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
}

type checkResponse struct {
	Ok      bool             `json:"ok"`
	Checks  *geom.CrossCheck `json:"checks"`
	Summary string           `json:"summary"`
}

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
