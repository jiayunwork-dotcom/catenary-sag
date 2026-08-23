// Package tension 提供“由目标索长反解水平张力”的数值求解，以及温度
// 伸长的薄层处理。
//
// 正问题（internal/geom）给定水平张力 H 直接给出索长；这里把问题
// 倒过来：给定档距、高差、单位重量与目标索长，用二分法反解 H。
// 二分迭代设有最大次数与收敛容差，不收敛时返回错误而不是静默输出
// 一个错误数值。
package tension

// DefaultMaxIterations 是反解默认的最大迭代次数。
const DefaultMaxIterations = 200

// DefaultTolerance 是默认的相对长度容差：|L−L_target| ≤ tol·L_target。
const DefaultTolerance = 1e-9

// SolveOptions 控制反解的行为。
type SolveOptions struct {
	MaxIterations int     // 最大二分次数，≤0 时用 DefaultMaxIterations
	Tolerance     float64 // 相对容差，≤0 时用 DefaultTolerance
}

// effectiveMaxIterations 回填选项默认值。
func (o SolveOptions) effectiveMaxIterations() int {
	if o.MaxIterations > 0 {
		return o.MaxIterations
	}
	return DefaultMaxIterations
}

// effectiveTolerance 回填容差默认值。
func (o SolveOptions) effectiveTolerance() float64 {
	if o.Tolerance > 0 {
		return o.Tolerance
	}
	return DefaultTolerance
}
