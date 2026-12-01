package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 2 {
		return 0, 0, errors.New("invalid data")
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, errors.New("invalid steps")
	}

	timeDuration, err := time.ParseDuration(dataSlice[1])

	if err != nil {
		return 0, 0, fmt.Errorf("invalid steps format: %w", err)
	}

	if timeDuration <= 0 {
		return 0, 0, errors.New("invalid time")
	}

	return steps, timeDuration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, timeDuration, err := parsePackage(data)

	if err != nil {
		fmt.Println("failed to extract data")
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distance := float64(steps) * stepLength

	distance = distance / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, timeDuration)

	if err != nil {
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, calories)

	return result
}
