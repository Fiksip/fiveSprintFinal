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
	// TODO: добавить поля
	Steps                 int           // кол-во шагов
	TrainingType          string        // тип тренировки
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // персональные данные пользователя
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	// разделили строку на слайс строк и проверил длину слайса
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid format")
	}

	// преобразовали первый элемент слайса кол-во шагов в int и проверил на ошибки
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("invalid steps: must be an integer")
	}

	//  сохранил значение типа тренировки, преобразовали третий элемент слайса и проверил на ошибки
	t.Steps = steps
	t.TrainingType = strings.TrimSpace(parts[1])

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return err
	}

	if duration <= 0 {
		return errors.New("invalid duration: must be a valid time format")
	}
	t.Duration = duration
	return nil

}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	// вычислил дистанцию и среднюю скорость с помощью пакета spentenergy
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// проверил какой вид тренировки содержится в структуре и рассчитал калории для каждой тренировки
	var calories float64
	var err error
	switch strings.ToLower(t.TrainingType) {
	case "бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("unknown training type")
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories), nil

}
