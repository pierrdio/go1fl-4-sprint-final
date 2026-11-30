package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 3 {
		return 0, "", 0, errors.New("invalid data")
	}

	activity := dataSlice[1]

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("invalid steps")
	}

	timeDuration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, err
	}

	if timeDuration <= 0 {
		return 0, "", 0, errors.New("invalid time")
	}

	return steps, activity, timeDuration, nil
}

func distance(steps int, height float64) float64 {
	stepLen := height * stepLengthCoefficient

	dist := float64(steps) * stepLen

	return dist / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)

	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, timeDuration, err := parseTraining(data)

	if steps <= 0 || activity == "" || timeDuration <= 0 {
		log.Println(err)
	}

	var result string

	dist := distance(steps, height)

	avgSpeed := meanSpeed(steps, height, timeDuration)

	switch activity {
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, timeDuration)
		if err != nil {
			return "", err
		}

		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity,
			timeDuration.Hours(),
			dist,
			avgSpeed,
			calories,
		)

	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, timeDuration)
		if err != nil {
			return "", err
		}

		result = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			activity,
			timeDuration.Hours(),
			dist,
			avgSpeed,
			calories,
		)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return result, err
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var calories float64

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return calories, errors.New("invalid slice")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	durationInMin := duration.Minutes()

	calories = (weight * avgSpeed * durationInMin) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var calories float64

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return calories, errors.New("invalid slice")
	}

	avgSpeed := meanSpeed(steps, height, duration)

	durationInMin := duration.Minutes()

	calories = (weight * avgSpeed * durationInMin) / minInH

	calories *= walkingCaloriesCoefficient

	return calories, nil
}
