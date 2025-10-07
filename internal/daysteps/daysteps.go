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

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

var (
	errInput            = errors.New("input error")
	errStepsNegative    = errors.New("steps must be greater than 0")
	errDurationNegative = errors.New("duration must be greater than 0")
)

func (ds *DaySteps) Parse(datastring string) (err error) {
	var duration time.Duration
	inputData := strings.Split(datastring, ",")

	if len(inputData) != 2 {
		return errors.Join(errInput, errors.New("number of args != 2"))
	}

	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return errors.Join(errInput, err)
	}
	if steps <= 0 {
		return errors.Join(errInput, errStepsNegative)
	}

	duration, err = time.ParseDuration(inputData[1])

	if err != nil {
		return errors.Join(errInput, err)
	}
	if duration <= 0 {
		return errors.Join(errInput, errDurationNegative)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", errors.Join(errInput, errStepsNegative)
	}

	distanceInKm := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", distanceInKm) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result, nil
}
