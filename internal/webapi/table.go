package webapi

import (
	"errors"
	"net/http"

	"catenary-sag/internal/geom"
)

type tableRequest struct {
	Span       float64 `json:"span"`
	HeightDiff float64 `json:"height_diff"`
	Weight     float64 `json:"weight"`
	HMin       float64 `json:"h_min"`
	HMax       float64 `json:"h_max"`
	Steps      int     `json:"steps,omitempty"`
}

type tableResponse struct {
	Ok    bool                `json:"ok"`
	Table *geom.ScenarioTable `json:"table"`
}

func (s *Server) handleTable(w http.ResponseWriter, r *http.Request) {
	var req tableRequest
	if err := decodeJSON(r, &req); err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	if req.Steps <= 1 {
		req.Steps = 11
	}
	if req.HMin <= 0 {
		apiFail(w, http.StatusBadRequest, errors.New("h_min must be positive"))
		return
	}
	if req.HMax <= req.HMin {
		apiFail(w, http.StatusBadRequest,
			errors.New("h_max must be greater than h_min"))
		return
	}
	grid := geom.TensionGrid(req.HMin, req.HMax, req.Steps)
	table, err := geom.BuildScenarioTable(req.Span, req.Weight, req.HeightDiff, grid)
	if err != nil {
		apiFail(w, http.StatusBadRequest, err)
		return
	}
	apiOK(w, http.StatusOK, tableResponse{Ok: true, Table: table})
}
