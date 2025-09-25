package trainings

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t Training) Calories() (float64, error) {
	switch strings.ToLower(t.TrainingType) {
	case "ходьба":
		return spentenergy.WalkingSpentCalories(
			t.Steps,
			t.Personal.Weight,
			t.Personal.Height,
			t.Duration,
		)
	case "бег":
		return spentenergy.RunningSpentCalories(
			t.Steps,
			t.Personal.Weight,
			t.Personal.Height,
			t.Duration,
		)
	default:
		return 0, fmt.Errorf("неизвестный тип тренировки")
	}
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	sliceData := strings.Split(datastring, ",")
	if len(sliceData) != 3 {
		return errors.New("invalid data: expected 'steps,trainingType,duration'")
	}
	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid data: steps must be > 0")
	}
	t.Steps = steps

	typ := sliceData[1]
	if typ == "" {
		return fmt.Errorf("invalid data: training type is empty")
	}
	t.TrainingType = typ

	walk, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return err
	}
	if walk <= 0 {
		return fmt.Errorf("invalid duration: %w", err)
	}
	t.Duration = walk
	return nil
}

func (t Training) ActionInfo() (string, error) {
	switch strings.ToLower(t.TrainingType) {
	case "ходьба", "бег":
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	calories, err := t.Calories()
	if err != nil {
		return "", err
	}
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	avgSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		avgSpeed,
		calories,
	)

	return result, nil
}
