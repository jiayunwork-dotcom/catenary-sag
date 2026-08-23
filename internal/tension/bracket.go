package tension

import (
	"math"

	"catenary-sag/internal/geom"
)

// lengthForTension 在给定水平张力 H 下构造悬链线并返回索长。
// H 必须为正；输入由调用方先校验。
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

// bracketHi 从估值出发倍增扩张，直到该张力下索长严格小于目标，
// 保证二分上界处残差为负。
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

// bracketLo 返回一个残差为正（索长大于目标）的下界。
// 张力趋近 0 时索长趋近无穷，取极小张力即可保证。
func bracketLo(weight float64) float64 {
	lo := weight * 1e-6
	if lo <= 0 {
		lo = 1e-12
	}
	return lo
}
