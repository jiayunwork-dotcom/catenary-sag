package geom

import "fmt"

// describeSag 生成弧垂核算的单行中文摘要（供 CLI 输出）。
func describeSag(sag, length, lowX float64) string {
	return fmt.Sprintf(
		"sag=%.6g m, cable_length=%.6g m, low_point_x=%.6g m",
		sag, length, lowX)
}

// FormatReport 把完整报告排版为多行文本。
func (r *SagReport) FormatReport() string {
	var buf string
	write := func(format string, a ...any) {
		buf += fmt.Sprintf(format, a...) + "\n"
	}
	write("span=%.6g m, height_diff=%.6g m, weight=%.6g N/m, tension H=%.6g N",
		r.Span, r.HeightDiff, r.Weight, r.Tension)
	write("catenary parameter c=H/w = %.6g m", r.C)
	write("sag = %.6g m (max drop below chord, at x=%.6g m)", r.Sag, r.XMax)
	write("lowest point x = %.6g m, y = %.6g m", r.LowX, r.LowY)
	write("cable length L = %.6g m (hyperbolic); chord = %.6g m", r.Len, r.Chord)
	write("sag/span = %.4g -> %s", r.SagRatio, r.Regime)
	write("parabolic approx: sag %.6g m (rel err %.4g), length %.6g m (rel err %.4g)",
		r.ParabSag, r.SagErr, r.ParabLen, r.LenErr)
	if r.Warning != "" {
		write("warning: %s", r.Warning)
	}
	return buf
}

// FormatProfile 把剖面打印成紧凑表格。
func FormatProfile(p *Profile) string {
	var buf string
	for _, pt := range p.Points {
		buf += fmt.Sprintf("%.6g %.6g\n", pt.X, pt.Y)
	}
	return buf
}

// FormatLowPoint 打印最低点信息。
func FormatLowPoint(lp LowPoint) string {
	return fmt.Sprintf("low_point x=%.6g m, y=%.6g m", lp.X, lp.Y)
}
