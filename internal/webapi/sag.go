package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
)

type sagRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
}

type sagResponse struct {
	Ok     bool            `json:"ok"`
	Result *geom.SagReport `json:"result"`
}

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
	if rep != nil {
		rep.Sag = geom.HoldSagLive(rep.Sag)
	}
	apiOK(w, http.StatusOK, sagResponse{Ok: true, Result: rep})
}
