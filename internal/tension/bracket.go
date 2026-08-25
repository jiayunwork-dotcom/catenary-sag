package tension

import (
	"math"

	"catenary-sag/internal/geom"
)

func lengthForTension(span, weight, heightDiff, tension float64) (float64, error) {
	cat, err := geom.NewCatenary(geom.Params{
		Span:       span,
		HeightDiff: heightDiff,
		Tension:    tension,
		Weight:     weight,
	})
	if err != nil {
		return 0, err
	}
	return cat.Length(), nil
}

func bracketHi(span, weight, heightDiff, targetLength, guess float64) (float64, error) {
	hi := guess
	if hi <= 0 {
		hi = weight * 1e3
	}
	for i := 0; i < 80; i++ {
		l, err := lengthForTension(span, weight, heightDiff, hi)
		if err != nil {
			return 0, err
		}
		if math.IsInf(l, 0) || l > targetLength {
			hi *= 2
			continue
		}
		if l < targetLength {
			return hi, nil
		}
		hi *= 2
	}
	return 0, ErrNoUpperBracket
}

func bracketLo(weight float64) float64 {
	lo := weight * 1e-6
	if lo <= 0 {
		lo = 1e-12
	}
	return lo
}
