package geom

import (
	"fmt"
	"math"
)

const validationTolerance = 1e-9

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

func ValidateAlpha(alpha float64) error {
	if !isFinite(alpha) {
		return fmt.Errorf("alpha must be a finite number, got %v", alpha)
	}
	if alpha < 0 {
		return fmt.Errorf("alpha must be non-negative, got %v", alpha)
	}
	return nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
