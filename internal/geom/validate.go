package geom

import (
	"fmt"
	"math"
)

// validationTolerance 用于校验层判断数值是否“有效”：既不是 NaN，
// 也不因为除零而失去意义。
const validationTolerance = 1e-9

// Validate 校验输入参数。任何非法输入都返回明确错误而不是静默计算：
//
//	档距、张力、单位重量必须为正；数值必须是有限实数。
func (p *Params) Validate() error {
	if !isFinite(p.Span) || p.Span <= validationTolerance {
		return fmt.Errorf("span must be positive, got %v", p.Span)
	}
	if !isFinite(p.Tension) || p.Tension <= validationTolerance {
		return fmt.Errorf("tension H must be positive, got %v", p.Tension)
	}
	if !isFinite(p.Weight) || p.Weight <= validationTolerance {
		return fmt.Errorf("weight per unit length must be positive, got %v", p.Weight)
	}
	if !isFinite(p.HeightDiff) {
		return fmt.Errorf("height_diff must be a finite number, got %v", p.HeightDiff)
	}
	return nil
}

// ValidateTensionInput 校验反解张力所需的参数与目标索长。
// 目标索长必须严格大于弦长 √(ℓ²+Δh²)，否则悬链线不存在。
func ValidateTensionInput(span, weight, heightDiff, targetLength float64) error {
	if !isFinite(span) || span <= validationTolerance {
		return fmt.Errorf("span must be positive, got %v", span)
	}
	if !isFinite(weight) || weight <= validationTolerance {
		return fmt.Errorf("weight per unit length must be positive, got %v", weight)
	}
	if !isFinite(heightDiff) {
		return fmt.Errorf("height_diff must be a finite number, got %v", heightDiff)
	}
	if !isFinite(targetLength) || targetLength <= validationTolerance {
		return fmt.Errorf("target_length must be positive, got %v", targetLength)
	}
	chord := math.Hypot(span, heightDiff)
	if targetLength <= chord {
		return fmt.Errorf(
			"target_length %.6g must exceed chord length %.6g between the supports",
			targetLength, chord)
	}
	return nil
}

// ValidateAlpha 校验热膨胀系数：允许缺省 0，但不允许负值。
func ValidateAlpha(alpha float64) error {
	if !isFinite(alpha) {
		return fmt.Errorf("alpha must be a finite number, got %v", alpha)
	}
	if alpha < 0 {
		return fmt.Errorf("alpha must be non-negative, got %v", alpha)
	}
	return nil
}

// isFinite 判断 v 是否为有限实数（排除 NaN 与 ±Inf）。
func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
