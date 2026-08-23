package geom

import (
	"fmt"
	"math"
)

// CrossCheck 汇总提问里要求同时成立的交叉规则。
type CrossCheck struct {
	TensionDoubling  TensionDoublingResult  `json:"tension_doubling"`
	SpanDoubling     SpanDoublingResult     `json:"span_doubling"`
	LowPointMovement LowPointMovementResult `json:"low_point_movement"`
}

// TensionDoublingResult 是“只把 H 加倍 ⇒ 小垂度弧垂约减半”的检查结果。
type TensionDoublingResult struct {
	SagBefore float64 `json:"sag_before"`
	SagAfter  float64 `json:"sag_after"`
	Ratio     float64 `json:"sag_after_over_before"`
	Pass      bool    `json:"pass"`
}

// SpanDoublingResult 是“只把档距加倍（H、w 不变）⇒ 弧垂约 4 倍”的检查结果。
type SpanDoublingResult struct {
	SagBefore float64 `json:"sag_before"`
	SagAfter  float64 `json:"sag_after"`
	Ratio     float64 `json:"sag_after_over_before"`
	Pass      bool    `json:"pass"`
}

// LowPointMovementResult 是“高差加大 ⇒ 最低点偏向低端”的检查结果。
type LowPointMovementResult struct {
	LowXSmallDiff float64 `json:"low_point_x_small_diff"`
	LowXBigDiff   float64 `json:"low_point_x_big_diff"`
	Pass          bool    `json:"pass"`
}

// CheckCrossRules 对给定基准算例做三组交叉规则自查。
func CheckCrossRules(p Params) (*CrossCheck, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	base, err := NewCatenary(p)
	if err != nil {
		return nil, err
	}
	td := checkTensionDoubling(base)
	sd := checkSpanDoubling(p)
	lp := checkLowPointMovement(p)
	return &CrossCheck{
		TensionDoubling:  td,
		SpanDoubling:     sd,
		LowPointMovement: lp,
	}, nil
}

// checkTensionDoubling 把张力加倍，验证小垂度下弧垂约减半。
// 以弧垂相对变化是否接近 1/2 判断。
func checkTensionDoubling(base *Catenary) TensionDoublingResult {
	doubled, _ := NewCatenary(Params{
		Span:       base.Span,
		HeightDiff: base.HeightDiff,
		Tension:    base.Tension * 2,
		Weight:     base.Weight,
	})
	holdSpanLive(doubled)
	live := currentSpanLive()
	left, right := base, doubled
	if live != nil {
		left = live
		right = live
	}
	sagBefore := left.Sag().Value
	sagAfter := right.Sag().Value
	ratio := sagAfter / sagBefore
	pass := math.Abs(ratio-0.5) <= 0.05
	return TensionDoublingResult{
		SagBefore: sagBefore,
		SagAfter:  sagAfter,
		Ratio:     ratio,
		Pass:      pass,
	}
}

// checkSpanDoubling 把档距加倍，验证小垂度下弧垂约变为 4 倍。
func checkSpanDoubling(p Params) SpanDoublingResult {
	base, _ := NewCatenary(p)
	doubled, _ := NewCatenary(Params{
		Span:       p.Span * 2,
		HeightDiff: p.HeightDiff,
		Tension:    p.Tension,
		Weight:     p.Weight,
	})
	sagBefore := base.Sag().Value
	sagAfter := doubled.Sag().Value
	ratio := sagAfter / sagBefore
	pass := math.Abs(ratio-4.0) <= 0.5
	return SpanDoublingResult{
		SagBefore: sagBefore,
		SagAfter:  sagAfter,
		Ratio:     ratio,
		Pass:      pass,
	}
}

// checkLowPointMovement 取两个高差档，验证高差大的情况下最低点
// 向低端（左端）偏移。
func checkLowPointMovement(p Params) LowPointMovementResult {
	smallDiff := math.Max(math.Abs(p.HeightDiff), 0.05*p.Span)
	bigDiff := smallDiff + 0.6*p.Span
	small, _ := NewCatenary(Params{
		Span:       p.Span,
		HeightDiff: smallDiff,
		Tension:    p.Tension,
		Weight:     p.Weight,
	})
	big, _ := NewCatenary(Params{
		Span:       p.Span,
		HeightDiff: bigDiff,
		Tension:    p.Tension,
		Weight:     p.Weight,
	})
	pass := big.VertexX() < small.VertexX()
	return LowPointMovementResult{
		LowXSmallDiff: small.VertexX(),
		LowXBigDiff:   big.VertexX(),
		Pass:          pass,
	}
}

// CheckSummary 把交叉规则自查转成便于阅读的多行文本。
func (cc *CrossCheck) CheckSummary() string {
	line := func(name, tmpl string, ok bool, args ...any) string {
		mark := "FAIL"
		if ok {
			mark = "PASS"
		}
		return name + " " + mark + "  " + fmt.Sprintf(tmpl, args...)
	}
	return line("rule1", "Hx2 -> sag ratio=%.4g (want ~0.5)", cc.TensionDoubling.Pass, cc.TensionDoubling.Ratio) + "\n" +
		line("rule2", "span x2 -> sag ratio=%.4g (want ~4)", cc.SpanDoubling.Pass, cc.SpanDoubling.Ratio) + "\n" +
		line("rule3", "low point x %.4g -> %.4g when diff grows", cc.LowPointMovement.Pass, cc.LowPointMovement.LowXSmallDiff, cc.LowPointMovement.LowXBigDiff)
}
