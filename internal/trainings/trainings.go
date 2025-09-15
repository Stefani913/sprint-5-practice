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

func (t *Training) Parse(datastring string) (err error) {
	sliceS := strings.Split(datastring, ",")

	if len(sliceS) != 3 {
		return errors.New("parts len is less then 3")
	}

	steps, err := strconv.Atoi(sliceS[0])
	if err != nil {
		return err
	}
	if steps < 1 {
		return errors.New("cannot be less then 1")
	}
	t.Steps = steps

	t.TrainingType = sliceS[1]

	duration, err := time.ParseDuration(sliceS[2])
	if err != nil {
		return err
	}

	if duration < 1 {
		return errors.New("cannot be less then 1")
	}

	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var report string

	switch t.TrainingType {
	case "Бег":
		{
			spentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
			if err != nil {
				return "", err
			}
			report = getReport(distance, meanSpeed, spentCalories, t.TrainingType, t.Duration)
		}
	case "Ходьба":
		{
			spentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
			if err != nil {
				return "", err
			}
			report = getReport(distance, meanSpeed, spentCalories, t.TrainingType, t.Duration)
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return report, nil
}

func getReport(distance, meanSpeed, spentCalories float64, trainingType string, duration time.Duration) string {
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		trainingType, duration.Hours(), distance, meanSpeed, spentCalories)
}
