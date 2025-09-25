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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if err := checkParameters(steps, weight, height, duration); err != nil {
		return 0, err
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * avgSpeed * durationInMinutes) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if err := checkParameters(steps, weight, height, duration); err != nil {
		return 0, err
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * avgSpeed * durationInMinutes) / minInH
	return calories, nil
}

func checkParameters(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return errors.New("steps must be positive")
	}
	if weight <= 0 {
		return errors.New("weight must be positive")
	}
	if height <= 0 {
		return errors.New("height must be positive")
	}
	if duration <= 0 {
		return errors.New("duration must be positive")
	}
	return nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	if steps <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return dist / hours
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return (float64(steps) * (height * stepLengthCoefficient)) / mInKm
}
