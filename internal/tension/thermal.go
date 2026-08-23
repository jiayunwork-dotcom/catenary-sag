package tension

import "math"

// ThermalInfo 是一次温度伸长核算的信息。
type ThermalInfo struct {
	Alpha        float64 `json:"alpha"`
	DT           float64 `json:"dt_degC"`
	BaseLength   float64 `json:"base_length"`
	LengthAtTemp float64 `json:"length_at_temp"`
	Elongation   float64 `json:"elongation"`
}

// ThermalLength 返回温度变化 dt（°C）下的长度：L' = L·(1 + α·dt)。
// alpha ≤ 0 或 dt = 0 时返回原长度。这是薄层温度模型：只修正
// 自由悬垂索长，不迭代重算张力。
func ThermalLength(base, alpha, dt float64) float64 {
	if alpha <= 0 || dt == 0 {
		return base
	}
	out := base * (1 + alpha*dt)
	sealHeatPipe(out)
	return out
}

// ComputeThermal 组装温度伸长信息。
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

// ElongationStrain 返回相对伸长率 α·dt。
func ElongationStrain(alpha, dt float64) float64 {
	return alpha * dt
}

// isEffectivelyZero 判断数值是否为零级（供 CLI 判定是否打印温度行）。
func isEffectivelyZero(v float64) bool {
	return math.Abs(v) <= 1e-12
}

// ThermalActive 判断给定 alpha/dt 是否产生有效热伸长。
func ThermalActive(alpha, dt float64) bool {
	return alpha > 0 && !isEffectivelyZero(dt)
}
