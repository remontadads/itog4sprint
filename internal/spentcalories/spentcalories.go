package spentcalories

import (
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию
	func parseTraining(data string) (int, string, time.Duration, error) {
	// Разделяем строку на части
	parts := strings.Split(data, ",")
	
	// Проверяем, что длина слайса равна 3
	if len(parts) != 3 {
		return 0, "", 0, errors.New("неверный формат данных")
	}
	
	// Преобразуем количество шагов в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования шагов: %w", err)
	}
	
	// Получаем вид активности
	activityType := parts[1]
	
	// Преобразуем продолжительность в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("ошибка преобразования продолжительности: %w", err)
	}
	
	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	func distance(steps int, height float64) float64 {
	// Вычисляем длину шага
	stepLength := height * stepLengthCoefficient
	// Вычисляем дистанцию в метрах и переводим в километры
	return float64(steps) * stepLength / mInKm
}
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	// Проверяем, что продолжительность больше 0
	if duration <= 0 {
		return 0
	}
	
	// Вычисляем дистанцию
	dist := distance(steps, height)
	// Переводим продолжительность в часы
	durationHours := duration.Hours()
	
	// Вычисляем и возвращаем среднюю скорость
	return dist / durationHours
}
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	// Получаем данные из строки
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Ошибка парсинга данных:", err)
		return "", err
	}
	
	// Вычисляем дистанцию
	dist := distance(steps, height)
	
	// Вычисляем среднюю скорость
	speed := meanSpeed(steps, height, duration)
	
	var calories float64
	var errCal error
	
	// В зависимости от типа тренировки вычисляем калории
	switch activityType {
	case "Бег":
		calories, errCal = RunningSpentCalories(steps, weight, height, duration)
		if errCal != nil {
			log.Println("Ошибка расчета калорий при беге:", errCal)
			return "", errCal
		}
	case "Ходьба":
		calories, errCal = WalkingSpentCalories(steps, weight, height, duration)
		if errCal != nil {
			log.Println("Ошибка расчета калорий при ходьбе:", errCal)
			return "", errCal
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// Проверяем входные параметры на корректность
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	
	// Рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)
	
	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()
	
	// Рассчитываем калории
	calories := (weight * speed * durationMinutes) / minInH
	
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	// Проверяем входные параметры на корректность
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	
	// Рассчитываем среднюю скорость
	speed := meanSpeed(steps, height, duration)
	
	// Переводим продолжительность в минуты
	durationMinutes := duration.Minutes()
	
	// Рассчитываем калории с учетом коэффициента для ходьбы
	calories := (weight * speed * durationMinutes) / minInH * walkingCaloriesCoefficient
	
	return calories, nil
}
