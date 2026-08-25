package geom

import (
	"math"
	"strings"
	"testing"
)

func near(a, b, rtol float64) bool {
	return math.Abs(a-b) <= rtol*math.Max(1, math.Abs(b))
}

func TestInvalidInputsRejected(t *testing.T) {
	cases := []Params{
		{Span: 0, Tension: 50000, Weight: 50},
		{Span: -100, Tension: 50000, Weight: 50},
		{Span: 300, Tension: 0, Weight: 50},
		{Span: 300, Tension: -50000, Weight: 50},
		{Span: 300, Tension: 50000, Weight: 0},
		{Span: 300, Tension: 50000, Weight: -50},
		{Span: math.NaN(), Tension: 50000, Weight: 50},
		{Span: 300, Tension: math.Inf(1), Weight: 50},
	}
	for i, p := range cases {
		if _, err := NewCatenary(p); err == nil {
			t.Errorf("case %d: NewCatenary(%+v) = nil error, want error", i, p)
		}
	}
}

func TestEqualHeightLowPointAtMidSpan(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	got := cat.VertexX()
	want := 150.0
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("VertexX = %v, want %v (mid-span)", got, want)
	}
}

func TestLevelSpanMidSagFormula(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	c := cat.C()
	want := c * (math.Cosh(300/(2*c)) - 1)
	got := cat.Sag().Value
	if !near(got, want, 1e-9) {
		t.Errorf("Sag = %v, want %v (c*(cosh(l/2c)-1))", got, want)
	}
}

func TestDoublingTensionHalvesSmallSag(t *testing.T) {
	base := Params{Span: 300, Tension: 50000, Weight: 50}
	low, err := NewCatenary(base)
	if err != nil {
		t.Fatalf("NewCatenary base: %v", err)
	}
	hi, err := NewCatenary(Params{Span: 300, Tension: 100000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary doubled: %v", err)
	}
	ratio := hi.Sag().Value / low.Sag().Value
	if math.Abs(ratio-0.5) > 0.02 {
		t.Errorf("sag ratio after doubling H = %v, want about 0.5", ratio)
	}
}

func TestDoublingSpanQuadruplesSmallSag(t *testing.T) {
	base := Params{Span: 300, Tension: 50000, Weight: 50}
	low, err := NewCatenary(base)
	if err != nil {
		t.Fatalf("NewCatenary base: %v", err)
	}
	doubled, err := NewCatenary(Params{Span: 600, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary doubled: %v", err)
	}
	ratio := doubled.Sag().Value / low.Sag().Value
	if math.Abs(ratio-4.0) > 0.1 {
		t.Errorf("sag ratio after doubling span = %v, want about 4", ratio)
	}
}

func TestBoundaryHeightsSatisfied(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 200, HeightDiff: 8, Tension: 40000, Weight: 80})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	if y := cat.Y(0); math.Abs(y) > 1e-9 {
		t.Errorf("Y(0) = %v, want 0", y)
	}
	if y := cat.Y(200); !near(y, 8, 1e-9) {
		t.Errorf("Y(span) = %v, want 8", y)
	}
}

func TestCableLengthMatchesIntegral(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, HeightDiff: 12, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	got := cat.Length()
	const n = 100000
	dx := cat.Span / n
	var sum float64
	for i := 0; i < n; i++ {
		x := (float64(i) + 0.5) * dx
		slope := math.Sinh((x - cat.VertexX()) / cat.C())
		sum += math.Sqrt(1+slope*slope) * dx
	}
	if !near(got, sum, 1e-4) {
		t.Errorf("Length = %v, numeric integral = %v", got, sum)
	}
}

func TestLowPointShiftsTowardLowEnd(t *testing.T) {
	small, err := NewCatenary(Params{Span: 200, HeightDiff: 5, Tension: 40000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary small: %v", err)
	}
	big, err := NewCatenary(Params{Span: 200, HeightDiff: 80, Tension: 40000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary big: %v", err)
	}
	if big.VertexX() >= small.VertexX() {
		t.Errorf("low point x with big diff = %v, want < small diff x = %v",
			big.VertexX(), small.VertexX())
	}
}

func TestParabolicApproximationLargeSag(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 100, Tension: 2000, Weight: 100})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	trueSag := cat.Sag().Value
	trueLen := cat.Length()
	c := cat.C()
	closedSag := c * (math.Cosh(100/(2*c)) - 1)
	closedLen := 2 * c * math.Sinh(100/(2*c))
	if !near(trueSag, closedSag, 1e-9) {
		t.Errorf("sag = %v, want %v (hyperbolic closed form)", trueSag, closedSag)
	}
	if !near(trueLen, closedLen, 1e-9) {
		t.Errorf("length = %v, want %v (hyperbolic closed form)", trueLen, closedLen)
	}
	parabSag := ParabolicSag(100, 100, 2000)
	parabLen := ParabolicLength(100, 100, 2000)
	sagRel := math.Abs(parabSag-trueSag) / trueSag
	lenRel := math.Abs(parabLen-trueLen) / trueLen
	if sagRel <= 0.3 {
		t.Errorf("parabolic sag %v is only %.3f away from true %v; must be badly wrong for large sag",
			parabSag, sagRel, trueSag)
	}
	if lenRel <= 0.1 {
		t.Errorf("parabolic length %v is only %.3f away from true %v; must be badly wrong for large sag",
			parabLen, lenRel, trueLen)
	}
	if got := SagRegime(trueSag, 100); got != "large-sag" {
		t.Errorf("regime = %v, want large-sag", got)
	}
}

func TestProfileSampleEndpoints(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, HeightDiff: 10, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	prof := cat.BuildProfile(101)
	if len(prof.Points) != 101 {
		t.Fatalf("profile points = %d, want 101", len(prof.Points))
	}
	first, last := prof.Points[0], prof.Points[len(prof.Points)-1]
	if math.Abs(first.X) > 1e-12 || math.Abs(first.Y) > 1e-9 {
		t.Errorf("first point = %+v, want (0,0)", first)
	}
	if !near(last.X, 300, 1e-12) || !near(last.Y, 10, 1e-9) {
		t.Errorf("last point = %+v, want (300,10)", last)
	}
	if !near(prof.Sag, cat.Sag().Value, 1e-12) {
		t.Errorf("profile sag = %v, want %v", prof.Sag, cat.Sag().Value)
	}
	if !near(prof.Length, cat.Length(), 1e-12) {
		t.Errorf("profile length = %v, want %v", prof.Length, cat.Length())
	}
}

func TestSagRegimeClassification(t *testing.T) {
	if got := SagRegime(10, 300); got != "small-sag" {
		t.Errorf("SagRegime(10,300) = %v, want small-sag", got)
	}
	if got := SagRegime(45, 300); got != "moderate-sag" {
		t.Errorf("SagRegime(45,300) = %v, want moderate-sag", got)
	}
	if got := SagRegime(100, 100); got != "large-sag" {
		t.Errorf("SagRegime(100,100) = %v, want large-sag", got)
	}
}

func TestXAtHeightRoundTrip(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, HeightDiff: 12, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	xTarget := 200.0
	yTarget := cat.Y(xTarget)
	xBack, err := cat.XAtHeight(yTarget, 1)
	if err != nil {
		t.Fatalf("XAtHeight: %v", err)
	}
	if !near(xBack, xTarget, 1e-9) {
		t.Errorf("XAtHeight(Y(x)) = %v, want %v", xBack, xTarget)
	}
	if _, err := cat.XAtHeight(cat.YAtLowest()-1, 1); err == nil {
		t.Error("XAtHeight below lowest point = nil error, want error")
	}
}

func TestCrossRulesSelfCheck(t *testing.T) {
	cc, err := CheckCrossRules(Params{Span: 300, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("CheckCrossRules: %v", err)
	}
	if !cc.TensionDoubling.Pass {
		t.Errorf("tension doubling rule failed: %+v", cc.TensionDoubling)
	}
	if !cc.SpanDoubling.Pass {
		t.Errorf("span doubling rule failed: %+v", cc.SpanDoubling)
	}
	if !cc.LowPointMovement.Pass {
		t.Errorf("low point movement rule failed: %+v", cc.LowPointMovement)
	}
	sum := cc.CheckSummary()
	if !strings.Contains(sum, "PASS") {
		t.Errorf("CheckSummary missing PASS markers: %q", sum)
	}
}

func TestScenarioTableMonotonic(t *testing.T) {
	grid := TensionGrid(25000, 120000, 5)
	table, err := BuildScenarioTable(300, 50, 0, grid)
	if err != nil {
		t.Fatalf("BuildScenarioTable: %v", err)
	}
	if len(table.Rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(table.Rows))
	}
	for i := 1; i < len(table.Rows); i++ {
		if table.Rows[i].Sag >= table.Rows[i-1].Sag {
			t.Errorf("row %d sag = %v, want < previous %v (sag must shrink as H grows)",
				i, table.Rows[i].Sag, table.Rows[i-1].Sag)
		}
	}
	if table.Rows[0].Tension != 25000 || table.Rows[4].Tension != 120000 {
		t.Errorf("grid endpoints = %v..%v, want 25000..120000",
			table.Rows[0].Tension, table.Rows[4].Tension)
	}
}

func TestSlopeAtVertexZero(t *testing.T) {
	cat, err := NewCatenary(Params{Span: 300, HeightDiff: 10, Tension: 50000, Weight: 50})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	if s := cat.SlopeAtVertex(); s != 0 {
		t.Errorf("SlopeAtVertex = %v, want 0", s)
	}
	want := math.Tan(cat.AngleAt(0))
	if math.Abs(cat.SlopeAt(0)-want) > 1e-12 {
		t.Errorf("SlopeAt(0) = %v, want tan(angle) = %v", cat.SlopeAt(0), want)
	}
	v := cat.VerticalComponentAt(0)
	if !near(v, cat.Tension*cat.SlopeAt(0), 1e-12) {
		t.Errorf("VerticalComponentAt(0) = %v, want H*slope = %v", v, cat.Tension*cat.SlopeAt(0))
	}
	if m := cat.TensionMagnitudeAt(0); m <= cat.Tension {
		t.Errorf("TensionMagnitudeAt(0) = %v, want > H = %v", m, cat.Tension)
	}
}
