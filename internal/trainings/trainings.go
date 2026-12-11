package trainings

import (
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
	data := strings.Split(datastring, ",")

	if len(data) != 3 {
		return fmt.Errorf("некорректные данные")
	}

	steps, err := strconv.Atoi(data[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("шагов не может быть меньше 0")
	}

	duration, err := time.ParseDuration(data[2])
	if err != nil {
		return err
	}

	t.Steps = steps
	t.TrainingType = data[1]
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var calories float64

	if t.TrainingType == "Ходьба" { // нечто в IDE предлагает мне сделать через конструкцию swtich case, но мне и так удобно, если буду замечания я переделаю.
		result, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = result // думал создать еще var err Error но для меня выглядит как костыль, поэтому не стал. компилятор капризничает
	} else if t.TrainingType == "Бег" {
		result, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		calories = result
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	result := fmt.Sprintf(`
	Тип тренировки: %s
	Длительность: %2.f ч.
	Дистанция: %2.f.
	Скорость: %2.f км/ч
	Сожгли калорий: %2.f 
	`, t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)

	return result, nil
}
