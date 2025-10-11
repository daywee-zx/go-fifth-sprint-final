package trainings

import (
	"errors"
	"fmt"
	"log"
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

var (
	errInput            = errors.New("input error")
	errStepsNegative    = errors.New("steps must be greater than 0")
	errDurationNegative = errors.New("duration must be greater than 0")
)

func (t *Training) Parse(datastring string) (err error) {
	var duration time.Duration
	inputData := strings.Split(datastring, ",")

	if len(inputData) != 3 {
		return errors.Join(errInput, errors.New("number of args != 3"))
	}

	steps, err := strconv.Atoi(inputData[0])

	if err != nil {
		return errors.Join(errInput, err)
	}
	if steps <= 0 {
		return errors.Join(errInput, errStepsNegative)
	}

	duration, err = time.ParseDuration(inputData[2])

	if err != nil {
		return errors.Join(errInput, err)
	}
	if duration <= 0 {
		return errors.Join(errInput, errDurationNegative)
	}

	t.Steps = steps
	t.Duration = duration
	t.TrainingType = inputData[1]

	return nil
}

func (t Training) ActionInfo() (string, error) {
	var result string = fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType)
	var calories float64
	var err error

	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		{
			calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		}
	case "Ходьба":
		{
			calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		}
	default: //тестовая система принимает только ошибку на русском
		{
			return "", errors.Join(errInput, errors.New("неизвестный тип тренировки"))
		}
	}

	if err != nil {
		log.Println(fmt.Errorf("calories converting error: %w", err))
	}

	result += fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours()) +
		fmt.Sprintf("Дистанция: %.2f км.\n", distance) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", speed) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", calories)

	return result, nil
}
