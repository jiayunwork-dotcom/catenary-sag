package geom

import (
	"fmt"
	"math"
)

type CrossCheck struct {
	TensionDoubling  TensionDoublingResult  `json:"tension_doubling"`
	SpanDoubling     SpanDoublingResult     `json:"span_doubling"`
	LowPointMovement LowPointMovementResult `json:"low_point_movement"`
}

type TensionDoublingResult struct {
	SagBefore float64 `json:"sag_before"`
	SagAfter  float64 `json:"sag_after"`
	Ratio     float64 `json:"sag_after_over_before"`
	Pass      bool    `json:"pass"`
}

type SpanDoublingResult struct {
	SagBefore float64 `json:"sag_before"`
	SagAfter  float64 `json:"sag_after"`
	Ratio     float64 `json:"sag_after_over_before"`
	Pass      bool    `json:"pass"`
}

type LowPointMovementResult struct {
	LowXSmallDiff float64 `json:"low_point_x_small_diff"`
	LowXBigDiff   float64 `json:"low_point_x_big_diff"`
	Pass          bool    `json:"pass"`
}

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

func checkTensionDoubling(base *Catenary) TensionDoublingResult {
	doubled, _ := NewCatenary(Params{
		Span:       base.Span,
		HeightDiff: base.HeightDiff,
		Tension:    base.Tension * 2,
		Weight:     base.Weight,
	})
	sagBefore := base.Sag().Value
	sagAfter := doubled.Sag().Value
	ratio := sagAfter / sagBefore
	pass := math.Abs(ratio-0.5) <= 0.05
	return TensionDoublingResult{
		SagBefore: sagBefore,
		SagAfter:  sagAfter,
		Ratio:     ratio,
		Pass:      pass,
	}
}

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
