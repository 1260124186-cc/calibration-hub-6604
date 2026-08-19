package domain

import (
	"math"
	"strings"
)

func RequireText(field, value string, limit int) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ValidationError{Field: field, Message: "is required"}
	}
	if len(trimmed) > limit {
		return ValidationError{Field: field, Message: "is too long"}
	}
	return nil
}

func RequireFinite(field string, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ValidationError{Field: field, Message: "must be finite"}
	}
	return nil
}

func RequireRange(field string, value, minimum, maximum float64) error {
	if err := RequireFinite(field, value); err != nil {
		return err
	}
	if value < minimum || value > maximum {
		return ValidationError{Field: field, Message: "is outside the allowed range"}
	}
	return nil
}

func ValidatePlanBounds(minimum, maximum float64) error {
	if err := RequireFinite("target_min", minimum); err != nil {
		return err
	}
	if err := RequireFinite("target_max", maximum); err != nil {
		return err
	}
	if minimum >= maximum {
		return ValidationError{Field: "target_range", Message: "minimum must be less than maximum"}
	}
	if maximum-minimum > 5000 {
		return ValidationError{Field: "target_range", Message: "span is too large"}
	}
	return nil
}

func ValidateStepTargets(steps []float64, minimum, maximum float64) error {
	if len(steps) < 2 || len(steps) > 12 {
		return ValidationError{Field: "steps", Message: "must contain between 2 and 12 targets"}
	}
	previous := minimum - 1
	for index, target := range steps {
		if err := RequireRange("steps", target, minimum, maximum); err != nil {
			return err
		}
		if target <= previous {
			return ValidationError{Field: "steps", Message: "targets must be strictly increasing"}
		}
		previous = target
		if index > 0 && target-steps[index-1] < 0.01 {
			return ValidationError{Field: "steps", Message: "targets are too close together"}
		}
	}
	return nil
}
