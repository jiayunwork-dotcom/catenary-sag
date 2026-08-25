package webapi

import (
	"net/http"

	"catenary-sag/internal/geom"
)

type profileRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Tension    float64 `json:"tension"`
	Weight     float64 `json:"weight"`
	Points     int     `json:"points,omitempty"`
}

type profileResponse struct {
	Ok      bool          `json:"ok"`
	Profile *geom.Profile `json:"profile"`
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	var req profileRequest
	if err := decodeJSON(r, &req); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	req.Span = geom.HoldSpanLive(req.Span)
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
