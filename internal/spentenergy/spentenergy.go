package spentenergy

import (
	"fmt"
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
	if steps <= 0 {
		return 0, fmt.Errorf("Шагов не может быть меньше 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес не может быть меньше 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост не может быть меньше 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность не может быть меньше 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH
	return (calories * walkingCaloriesCoefficient), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Шагов не может быть меньше 0")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("Вес не может быть меньше 0")
	}

	if height <= 0 {
		return 0, fmt.Errorf("Рост не может быть меньше 0")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность не может быть меньше 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 {
		return 0
	}

	if duration != 0 {
		d := Distance(steps, height)
		return d / duration.Hours()
	}

	return 0
}

func Distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient
	return (float64(steps) * stepLen) / float64(mInKm)
}
