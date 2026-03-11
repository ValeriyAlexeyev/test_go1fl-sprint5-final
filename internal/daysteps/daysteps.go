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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) error {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат строки")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	if steps <= 0 { // ноль и отрицательные шаги — ошибка
		return fmt.Errorf("количество шагов должно быть больше 0")
	}

	dur, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	if dur <= 0 { // нулевая и отрицательная продолжительность — ошибка
		return fmt.Errorf("продолжительность должна быть больше 0")
	}

	ds.Steps = steps
	ds.Duration = dur

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {

	dist := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(
		ds.Steps,
		ds.Weight,
		ds.Height,
		ds.Duration,
	)

	if err != nil {
		return "", err
	}

	res := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calories,
	)

	return res, nil
}
