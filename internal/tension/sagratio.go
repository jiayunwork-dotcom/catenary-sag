package tension

import (
	"errors"
	"math"

	"catenary-sag/internal/geom"
)

// ErrBadRatio 表示目标弧垂比不在可行区间。
var ErrBadRatio = errors.New("target sag/span ratio must be positive")

// SolveTensionBySagRatio 反解水平张力，使弧垂/档距等于给定比值 ratio。
//
// 弧垂随 H 单调递减（H↑ ⇒ sag↓，H→0 ⇒ sag→∞），因此残差
// g(H) = sag(H)/span − ratio 单调递减，可用二分求解。
// 与 SolveTension 一样，超迭代上限返回 ErrNotConverged。
func SolveTensionBySagRatio(span, weight, heightDiff, ratio float64, opts SolveOptions) (*SolveResult, error) {
	// 先校验档距/单位重量/高差：用任意正张力构造一次悬链线即可。
	if _, err := geom.NewCatenary(geom.Params{
		Span:       span,
		HeightDiff: heightDiff,
		Tension:    1,
		Weight:     weight,
	}); err != nil {
		return nil, err
	}
	if !isRatioValid(ratio) {
		return nil, ErrBadRatio
	}
	maxIter := opts.effectiveMaxIterations()
	tol := opts.effectiveTolerance()

	lo := bracketLo(weight)
	hi, err := bracketHiRatio(span, weight, heightDiff, ratio, weight*1e3)
	if err != nil {
		return nil, err
	}

	tension, iterations, converged := runRatioBisection(
		span, weight, heightDiff, ratio, lo, hi, maxIter, tol)
	if !converged {
		return nil, notConverged(iterations)
	}

	cat, err := geom.NewCatenary(geom.Params{
		Span:       span,
		HeightDiff: heightDiff,
		Tension:    tension,
		Weight:     weight,
	})
	if err != nil {
		return nil, err
	}
	residual := math.Abs(cat.SagRatio() - ratio)
	return &SolveResult{
		Span:         span,
		Weight:       weight,
		HeightDiff:   heightDiff,
		TargetLength: 0,
		ChordLength:  cat.ChordLen(),
		Tension:      tension,
		Iterations:   iterations,
		Converged:    true,
		Residual:     residual / math.Max(1, ratio),
		Report:       geom.NewSagReport(cat),
	}, nil
}

// isRatioValid 判断目标弧垂比是否为正且有限。
func isRatioValid(r float64) bool {
	return !math.IsNaN(r) && !math.IsInf(r, 0) && r > 0
}

// sagRatioForTension 返回给定张力下的弧垂/档距比。
func sagRatioForTension(span, weight, heightDiff, tension float64) (float64, error) {
	cat, err := geom.NewCatenary(geom.Params{
		Span:       span,
		HeightDiff: heightDiff,
		Tension:    tension,
		Weight:     weight,
	})
	if err != nil {
		return 0, err
	}
	return cat.SagRatio(), nil
}

// bracketHiRatio 倍增扩张张力上界，直到弧垂比小于目标。
func bracketHiRatio(span, weight, heightDiff, ratio, guess float64) (float64, error) {
	hi := guess
	if hi <= 0 {
		hi = weight * 1e3
	}
	for i := 0; i < 80; i++ {
		r, err := sagRatioForTension(span, weight, heightDiff, hi)
		if err != nil {
			return 0, err
		}
		if math.IsNaN(r) || r > ratio {
			hi *= 2
			continue
		}
		if r < ratio {
			return hi, nil
		}
		hi *= 2
	}
	return 0, ErrNoUpperBracket
}

// runRatioBisection 对弧垂比残差做二分。
func runRatioBisection(span, weight, heightDiff, ratio, lo, hi float64, maxIter int, tol float64) (float64, int, bool) {
	for iter := 1; iter <= maxIter; iter++ {
		mid := (lo + hi) / 2
		r, err := sagRatioForTension(span, weight, heightDiff, mid)
		if err != nil {
			return 0, iter, false
		}
		g := r - ratio
		if g > 0 {
			lo = mid
		} else {
			hi = mid
		}
		if math.Abs(g) <= tol*math.Max(1, ratio) || (hi-lo) <= 1e-12*hi {
			return mid, iter, true
		}
	}
	return (lo + hi) / 2, maxIter, false
}
