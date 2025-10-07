package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

var (
	errInput            = errors.New("input error")
	errStepsNegative    = errors.New("steps must be greater than 0")
	errDurationNegative = errors.New("duration must be greater than 0")
	errInvalidBodyParam = errors.New("both body parameters must be greater than 0")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	result, err := RunningSpentCalories(steps, weight, height, duration)

	if err != nil {
		return 0.0, err
	}

	return result * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0.0, errors.Join(errInput, errStepsNegative)
	}
	if weight <= 0 || height <= 0 {
		return 0.0, errors.Join(errInput, errInvalidBodyParam)
	}
	if duration <= 0 {
		return 0.0, errors.Join(errInput, errDurationNegative)
	}

	speed := MeanSpeed(steps, height, duration)

	return (weight * speed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}

	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return (stepLength * float64(steps)) / mInKm
}
