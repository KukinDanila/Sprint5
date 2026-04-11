package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	s := strings.Split(datastring, ",")

	if len(s) != 2 {
		return fmt.Errorf("неверный формат данных: %s", datastring)
	}

	ds.Steps, err = strconv.Atoi(s[0])
	if err != nil {
		return err
	}

	ds.Duration, err = time.ParseDuration(s[1])
	if err != nil {
		return err
	}

	if ds.Steps <= 0 {
		return fmt.Errorf("количество шагов должно быть положительным")
	}

	if ds.Duration <= 0 {
		return fmt.Errorf("продолжительность должна быть положительной")
	}
	return err
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	if ds.Steps <= 0 {
		return "", fmt.Errorf("количество шагов должно быть положительным")
	}
	if ds.Duration <= 0 {
		return "", fmt.Errorf("продолжительность должна быть положительной")
	}
	if ds.Weight <= 0 {
		return "", fmt.Errorf("вес должен быть положительным")
	}
	if ds.Height <= 0 {
		return "", fmt.Errorf("рост должен быть положительным")
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil

}
