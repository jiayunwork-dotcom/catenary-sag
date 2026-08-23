package tension

import (
	"errors"
	"math"
	"testing"

	"catenary-sag/internal/geom"
)

// TestSolveTensionRecoversLength solves H for a known target length and
// checks that the resulting catenary reproduces the length.
func TestSolveTensionRecoversLength(t *testing.T) {
	span, weight := 300.0, 50.0
	target := 301.1262663032253 // length of the level 300 m span at H=50000
	res, err := SolveTension(span, weight, 0, target, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTension: %v", err)
	}
	if math.Abs(res.Tension-50000)/50000 > 1e-6 {
		t.Errorf("Tension = %v, want about 50000", res.Tension)
	}
	if math.Abs(res.Report.Len-target)/target > 1e-6 {
		t.Errorf("recovered length = %v, want %v", res.Report.Len, target)
	}
	if !res.Converged {
		t.Error("Converged = false, want true")
	}
	if res.Iterations < 1 || res.Iterations > DefaultMaxIterations {
		t.Errorf("Iterations = %d, want within [1, %d]", res.Iterations, DefaultMaxIterations)
	}
}

// TestSolveTensionRejectsShortTarget checks that a target length not
// exceeding the chord length is rejected with an error.
func TestSolveTensionRejectsShortTarget(t *testing.T) {
	if _, err := SolveTension(300, 50, 0, 300, SolveOptions{}); err == nil {
		t.Fatal("SolveTension(target=chord) = nil error, want error")
	}
	if _, err := SolveTension(300, 50, 0, 290, SolveOptions{}); err == nil {
		t.Fatal("SolveTension(target<chord) = nil error, want error")
	}
}

// TestSolveTensionNotConvergedOnTinyIterations checks the failure path:
// a tiny iteration limit yields an explicit not-converged error.
func TestSolveTensionNotConvergedOnTinyIterations(t *testing.T) {
	_, err := SolveTension(300, 50, 0, 301.13, SolveOptions{MaxIterations: 2})
	if err == nil {
		t.Fatal("SolveTension(maxIter=2) = nil error, want not-converged error")
	}
	if !errors.Is(err, ErrNotConverged) {
		t.Errorf("error = %v, want ErrNotConverged", err)
	}
}

// TestSolveTensionMonotonic checks that a longer target length leads to a
// smaller solved tension.
func TestSolveTensionMonotonic(t *testing.T) {
	short, err := SolveTension(300, 50, 0, 301.5, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTension short: %v", err)
	}
	long, err := SolveTension(300, 50, 0, 305.0, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTension long: %v", err)
	}
	if long.Tension >= short.Tension {
		t.Errorf("tension(long length)=%v, want < tension(short length)=%v",
			long.Tension, short.Tension)
	}
}

// TestSolveTensionUnequalHeights solves a span with a height difference
// and checks the low point moves toward the lower support.
func TestSolveTensionUnequalHeights(t *testing.T) {
	span, weight := 200.0, 50.0
	cat, err := geom.NewCatenary(geom.Params{Span: span, HeightDiff: 20, Tension: 40000, Weight: weight})
	if err != nil {
		t.Fatalf("NewCatenary: %v", err)
	}
	target := cat.Length()
	res, err := SolveTension(span, weight, 20, target, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTension: %v", err)
	}
	if math.Abs(res.Tension-40000)/40000 > 1e-6 {
		t.Errorf("Tension = %v, want about 40000", res.Tension)
	}
	if res.Report.LowX >= span/2 {
		t.Errorf("low point x = %v, want < mid-span %v for right-higher span",
			res.Report.LowX, span/2)
	}
}

// TestSolveTensionBySagRatio solves H for a target sag ratio and checks
// the resulting catenary reproduces that ratio.
func TestSolveTensionBySagRatio(t *testing.T) {
	span, weight := 300.0, 50.0
	ratio := 0.04 // sag/span = 4%
	res, err := SolveTensionBySagRatio(span, weight, 0, ratio, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTensionBySagRatio: %v", err)
	}
	if math.Abs(res.Report.SagRatio-ratio) > 1e-6 {
		t.Errorf("sag ratio = %v, want %v", res.Report.SagRatio, ratio)
	}
	// A larger target ratio must map to a smaller tension.
	resBig, err := SolveTensionBySagRatio(span, weight, 0, ratio*2, SolveOptions{})
	if err != nil {
		t.Fatalf("SolveTensionBySagRatio big: %v", err)
	}
	if resBig.Tension >= res.Tension {
		t.Errorf("tension(large ratio)=%v, want < tension(small ratio)=%v",
			resBig.Tension, res.Tension)
	}
	// Non-positive target ratios must be rejected.
	if _, err := SolveTensionBySagRatio(span, weight, 0, 0, SolveOptions{}); err == nil {
		t.Error("SolveTensionBySagRatio(ratio=0) = nil error, want error")
	}
	if _, err := SolveTensionBySagRatio(span, weight, 0, -0.1, SolveOptions{}); err == nil {
		t.Error("SolveTensionBySagRatio(ratio<0) = nil error, want error")
	}
}

// TestThermalLength checks the thin temperature model L' = L(1+alpha*dt).
func TestThermalLength(t *testing.T) {
	base := 300.0
	got := ThermalLength(base, 1.2e-5, 40)
	want := base * (1 + 1.2e-5*40)
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("ThermalLength = %v, want %v", got, want)
	}
	// Zero alpha must leave the length unchanged.
	if got := ThermalLength(base, 0, 40); got != base {
		t.Errorf("ThermalLength(alpha=0) = %v, want %v", got, base)
	}
	info := ComputeThermal(base, 1.2e-5, 40)
	if math.Abs(info.Elongation-(want-base)) > 1e-9 {
		t.Errorf("Elongation = %v, want %v", info.Elongation, want-base)
	}
}
