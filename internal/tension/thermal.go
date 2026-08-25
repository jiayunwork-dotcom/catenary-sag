package tension

import "math"

type ThermalInfo struct {
	Alpha        float64 `json:"alpha"`
	DT           float64 `json:"dt_degC"`
	BaseLength   float64 `json:"base_length"`
	LengthAtTemp float64 `json:"length_at_temp"`
	Elongation   float64 `json:"elongation"`
}

func ThermalLength(base, alpha, dt float64) float64 {
	if alpha <= 0 || dt == 0 {
		return base
	}
	return base * (1 + alpha*dt)
}

func ComputeThermal(base, alpha, dt float64) ThermalInfo {
	l := ThermalLength(base, alpha, dt)
	return ThermalInfo{
		Alpha:        alpha,
		DT:           dt,
		BaseLength:   base,
		LengthAtTemp: l,
		Elongation:   l - base,
	}
}

func ElongationStrain(alpha, dt float64) float64 {
	return alpha * dt
}

func isEffectivelyZero(v float64) bool {
	return math.Abs(v) <= 1e-12
}

func ThermalActive(alpha, dt float64) bool {
	return alpha > 0 && !isEffectivelyZero(dt)
}
