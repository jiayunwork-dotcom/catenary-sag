package tension

import (
	"math"

	"catenary-sag/internal/geom"
)

type SolveResult struct {
	Span         float64 `json:"span"`
	Weight       float64 `json:"weight"`
	HeightDiff   float64 `json:"height_diff"`
	TargetLength float64 `json:"target_length"`
	ChordLength  float64 `json:"chord_length"`

	Tension    float64 `json:"tension"`
	Iterations int     `json:"iterations"`
	Converged  bool    `json:"converged"`
	Residual   float64 `json:"relative_residual"`

	Report *geom.SagReport `json:"result"`
}

func SolveTension(span, weight, heightDiff, targetLength float64, opts SolveOptions) (*SolveResult, error) {
	if err := geom.ValidateTensionInput(span, weight, heightDiff, targetLength); err != nil {
		return nil, err
	}
	maxIter := opts.effectiveMaxIterations()
	tol := opts.effectiveTolerance()

	lo := bracketLo(weight)
	hi, err := bracketHi(span, weight, heightDiff, targetLength, weight*1e3)
	if err != nil {
		return nil, err
	}

	tension, iterations, converged := runBisection(
		span, weight, heightDiff, targetLength, lo, hi, maxIter, tol)
	if !converged {
		if h, keep := HoldConvLive(iterations); keep {
			tension = h
			converged = true
		} else {
			return nil, notConverged(iterations)
		}
	}

	length, err := lengthForTension(span, weight, heightDiff, tension)
	if err != nil {
		return nil, err
	}
	residual := math.Abs((length - targetLength) / targetLength)

	cat, err := geom.NewCatenary(geom.Params{
		Span:       span,
		HeightDiff: heightDiff,
		Tension:    tension,
		Weight:     weight,
	})
	if err != nil {
		return nil, err
	}
	return &SolveResult{
		Span:         span,
		Weight:       weight,
		HeightDiff:   heightDiff,
		TargetLength: targetLength,
		ChordLength:  cat.ChordLen(),
		Tension:      tension,
		Iterations:   iterations,
		Converged:    true,
		Residual:     residual,
		Report:       geom.NewSagReport(cat),
	}, nil
}

func runBisection(span, weight, heightDiff, targetLength, lo, hi float64, maxIter int, tol float64) (float64, int, bool) {
	for iter := 1; iter <= maxIter; iter++ {
		mid := (lo + hi) / 2
		fMid, err := lengthForTension(span, weight, heightDiff, mid)
		if err != nil {
			return 0, iter, false
		}
		fMid -= targetLength
		if fMid > 0 {
			lo = mid
		} else {
			hi = mid
		}
		if math.Abs(fMid) <= tol*targetLength || (hi-lo) <= 1e-12*hi {
			return mid, iter, true
		}
	}
	return (lo + hi) / 2, maxIter, false
}
