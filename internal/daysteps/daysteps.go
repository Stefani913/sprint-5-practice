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

func (ds *DaySteps) Parse(datastring string) (err error) {
	sliceStr := strings.Split(datastring, ",")

	if len(sliceStr) != 2 {
		return errors.New("parts len is less then 2")
	}

	steps, err := strconv.Atoi(sliceStr[0])
	if err != nil {
		return err
	}
	if steps < 1 {
		return errors.New("cannot be less then 1")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(sliceStr[1])
	if err != nil {
		return err
	}
	if duration < 1 {
		return errors.New("cannot be less then 1")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	spentCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, spentCalories), nil
}
