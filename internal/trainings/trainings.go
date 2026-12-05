package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными и записывает данные в соответствующие поля структуры Training.
func (t *Training) Parse(datastring string) (err error) {
	// "3456,Ходьба,3h00m"
	split := strings.Split(datastring, ",")
	if len(split) != 3 {
		return errors.New("invalid training data")
	}

	steps, err := strconv.Atoi(split[0])
	if err != nil {
		return err
	}
	if steps < 1 {
		return errors.New("invalid training data")
	}

	duration, err := time.ParseDuration(split[2])

	if err != nil {
		return err
	}
	if duration < 1 {
		return errors.New("invalid training data")
	}

	t.Steps = steps
	t.TrainingType = split[1]
	t.Duration = duration

	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был передан.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var (
		calories float64
		err      error
	)

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("invalid training data")
	}

	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	), nil
}
