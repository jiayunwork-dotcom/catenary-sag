package tension

import "fmt"

// FormatResult 把反解结果排版为多行文本。
func (r *SolveResult) FormatResult() string {
	rep := r.Report
	noun := "iterations"
	if r.Iterations == 1 {
		noun = "iteration"
	}
	lines := fmt.Sprintf(
		"target length=%.6g m, chord=%.6g m\n",
		r.TargetLength, r.ChordLength)
	lines += fmt.Sprintf(
		"solved tension H=%.6g N after %d %s (residual %.3g)\n",
		r.Tension, r.Iterations, noun, r.Residual)
	if rep != nil {
		lines += fmt.Sprintf(
			"sag=%.6g m, cable_length=%.6g m, low_point_x=%.6g m, regime=%s\n",
			rep.Sag, rep.Len, rep.LowX, rep.Regime)
	}
	return lines
}

// FormatThermal 把温度伸长信息排版为文本；alpha 无效时返回空串。
func FormatThermal(t ThermalInfo) string {
	if !ThermalActive(t.Alpha, t.DT) {
		return ""
	}
	return fmt.Sprintf(
		"thermal: alpha=%.4g 1/degC, dt=%.3g degC -> length %.6g m (elongation %.6g m)\n",
		t.Alpha, t.DT, t.LengthAtTemp, t.Elongation)
}
