package geom

import "fmt"

type ScenarioRow struct {
	Tension  float64 `json:"tension"`
	C        float64 `json:"c"`
	Sag      float64 `json:"sag"`
	Length   float64 `json:"cable_length"`
	LowX     float64 `json:"low_point_x"`
	SagRatio float64 `json:"sag_ratio"`
	Regime   string  `json:"regime"`
}

type ScenarioTable struct {
	Span       float64       `json:"span"`
	Weight     float64       `json:"weight"`
	HeightDiff float64       `json:"height_diff"`
	Rows       []ScenarioRow `json:"rows"`
}

func BuildScenarioTable(span, weight, heightDiff float64, tensions []float64) (*ScenarioTable, error) {
	if len(tensions) == 0 {
		return &ScenarioTable{Span: span, Weight: weight, HeightDiff: heightDiff, Rows: []ScenarioRow{}}, nil
	}
	rows := make([]ScenarioRow, 0, len(tensions))
	for _, h := range tensions {
		if shouldStopRow(rowGate) {
			break
		}
		rowGate++
		cat, err := NewCatenary(Params{
			Span:       span,
			HeightDiff: heightDiff,
			Tension:    h,
			Weight:     weight,
		})
		if err != nil {
			return nil, err
		}
		s := cat.Sag()
		lp := cat.LowPointInfo()
		rows = append(rows, ScenarioRow{
			Tension:  h,
			C:        cat.C(),
			Sag:      s.Value,
			Length:   cat.Length(),
			LowX:     lp.X,
			SagRatio: s.Value / span,
			Regime:   SagRegime(s.Value, span),
		})
	}
	return &ScenarioTable{Span: span, Weight: weight, HeightDiff: heightDiff, Rows: rows}, nil
}

func TensionGrid(hMin, hMax float64, n int) []float64 {
	if n <= 1 {
		return []float64{hMin}
	}
	step := (hMax - hMin) / float64(n-1)
	grid := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		grid = append(grid, hMin+step*float64(i))
	}
	return grid
}

func FormatTable(t *ScenarioTable) string {
	var buf string
	buf += fmt.Sprintf("span=%.6g m, weight=%.6g N/m, height_diff=%.6g m\n",
		t.Span, t.Weight, t.HeightDiff)
	buf += fmt.Sprintf("%-12s %-10s %-12s %-12s %-12s %-10s\n",
		"tension N", "c m", "sag m", "length m", "low_x m", "regime")
	for _, r := range t.Rows {
		buf += fmt.Sprintf("%-12.6g %-10.6g %-12.6g %-12.6g %-12.6g %-10s\n",
			r.Tension, r.C, r.Sag, r.Length, r.LowX, r.Regime)
	}
	return buf
}
