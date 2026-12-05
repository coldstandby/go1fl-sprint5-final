package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

var (
	errInvalidFormat   = errors.New("ожидались два поля прогулки через запятую")
	errInvalidSteps    = errors.New("число шагов прогулки должно быть положительным целым числом")
	errInvalidDuration = errors.New("укажите положительную длительность прогулки, например 50m")
)

// DaySteps хранит данные о дневной прогулке.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку формата "678,0h50m" и записывает значения в поля структуры DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {
	split := strings.Split(datastring, ",")
	if len(split) != 2 {
		return errInvalidFormat
	}

	steps, err := strconv.Atoi(split[0])
	if err != nil || steps <= 0 {
		return errInvalidSteps
	}

	duration, err := time.ParseDuration(split[1])
	if err != nil || duration <= 0 {
		return errInvalidDuration
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// ActionInfo формирует строку с информацией о прогулке и потраченных калориях.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	), nil
}
