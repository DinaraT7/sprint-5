package spentenergy

import (
	"time"
	"errors"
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

    if steps < 0 {
        return 0, errors.New("количество шагов не может быть отрицательным")
    }
    if weight <= 0 {
        return 0, errors.New("вес должен быть больше нуля")
    }
    if height <= 0 {
        return 0, errors.New("рост должен быть больше нуля")
    }
    if duration <= 0 {
        return 0, errors.New("длительность активности должна быть больше нуля")
    }

    speed := MeanSpeed(steps, height, duration)
    durationInMinutes := duration.Minutes()
    calories := (weight * speed * durationInMinutes) / minInH

    calories *= walkingCaloriesCoefficient
    return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

    if steps < 0 {
        return 0, errors.New("количество шагов не может быть отрицательным")
    }
    if weight <= 0 {
        return 0, errors.New("вес должен быть больше нуля")
    }
    if height <= 0 {
        return 0, errors.New("рост должен быть больше нуля")
    }
    if duration <= 0 {
        return 0, errors.New("длительность активности должна быть больше нуля")
    }

    speed := MeanSpeed(steps, height, duration)
    durationInMinutes := duration.Minutes()
    calories := (weight * speed * durationInMinutes) / minInH
    return calories, nil
}


func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
	return 0
}
distance := Distance(steps, height)
    durationInHours := duration.Hours()
    return distance / durationInHours
} 

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
    stepsFloat := float64(steps)
    
    stepLength := height * stepLengthCoefficient

    totalDistanceMeters := stepsFloat * stepLength
    
    distanceKm := totalDistanceMeters / mInKm
    
    return distanceKm
}

