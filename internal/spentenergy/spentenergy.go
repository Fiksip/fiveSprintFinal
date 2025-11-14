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
	// Проверка на входные параметры(больше 0 или нет)
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input parameters")
	}
	// Расчёт средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)

	// Перевод продолжительности в минуты
	durationMin := duration.Minutes()

	// Расчёт кол-во калорий потраченных при ходьбе
	calories := (weight * meanSpeed * durationMin) / minInH * walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// Проверка на входные параметры
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("invalid input parameters")
	}
	// Расчёт средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)

	// Перевод продолжительности в минуты
	durationMin := duration.Minutes()

	// Расчёт кол-во калорий
	calories := (weight * meanSpeed * durationMin) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	// Проверка на входные параметры
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}
	// Вычисление дистанции
	dist := Distance(steps, height)

	// Вычисление средней скорости
	hours := duration.Hours()

	// Проверка на кол-во часов
	if hours == 0 {
		return 0
	}
	return dist / hours
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	// Проверка на входные параметры
	if steps <= 0 || height <= 0 {
		return 0
	}
	// Расчёт длины шага
	stepLen := height * stepLengthCoefficient

	// Расчёт пройденных шагов
	distM := float64(steps) * stepLen
	return distM / mInKm
}
