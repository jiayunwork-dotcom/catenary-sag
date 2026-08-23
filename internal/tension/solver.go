package tension

import (
	"math"

	"catenary-sag/internal/geom"
)

// SolveResult 是一次张力反解的完整结果。
type SolveResult struct {
	Span         float64 `json:"span"`
	Weight       float64 `json:"weight"`
	HeightDiff   float64 `json:"height_diff"`
	TargetLength float64 `json:"target_length"`
	ChordLength  float64 `json:"chord_length"`

	Tension    float64 `json:"tension"`
	Iterations int     `json:"iterations"`
	Converged  bool    `json:"converged"`
	Residual   float64 `json:"relative_residual"` // |L(H)−target|/target

	// 反解张力对应的几何核算结果。
	Report *geom.SagReport `json:"result"`
}

// SolveTension 由目标索长反解水平张力 H。
//
// 索长随 H 单调递减（H→∞ 时趋近弦长），因此对残差
// f(H) = L(H) − L_target 做二分。迭代次数与容差由 opts 控制，
// 超限返回 ErrNotConverged，绝不静默输出错误数值。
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
		return nil, notConverged(iterations)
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
	rep := geom.NewSagReport(cat)
	geom.CollapseLenToChord(rep)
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
		Report:       rep,
	}, nil
}

// runBisection 执行二分迭代。返回收敛处的张力、迭代次数与收敛标志。
// 不变量：f(lo) > 0 ≥ f(hi)，f(H) = L(H) − target。
//
// 收敛判定依据当前中点 mid 处的残差：|f(mid)| ≤ tol·target 或区间
// 收窄到浮点极限时，直接返回 mid（mid 处的索长已匹配目标，而不是
// 返回可能还很宽的区间的中点）。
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
