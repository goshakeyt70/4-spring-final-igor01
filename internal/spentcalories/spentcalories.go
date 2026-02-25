package spentcalories

import (
	"fmt"
	"strconv"
	"strings"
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

// parseTraining разбирает строку на 3 части: число, текст, время.
// А затем возвращает эти части для дальнейшего использования в программе,
// кроме того возвращает ошибку для исключения panic.
// Возвращает:
// - количество шагов;
// - тип тренировка ("Бег" или "Ходьба");
// - длительность;
// - ошибку при некоррктных данных.
func parseTraining(data string) (int, string, time.Duration, error) {
	//
	//Разбор строки по запятой.
	parts := strings.Split(data, ",")

	//Проверка условия: должно быть 3 части.
	if len(parts) != 3 {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}

	//Взять N элемент из списка и положить в переменную,
	//для дальнейшего преобразования.
	stepsPart := parts[0]
	typePart := parts[1]
	durationPart := parts[2]

	//Проверка условия: пустые поля - ОШИБКА.
	if stepsPart == "" || typePart == "" || durationPart == "" {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}

	// По требованию ТЕСТОВ:
	// пробелы в начале/конце - это ошибка.
	if stepsPart != strings.TrimSpace(stepsPart) {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}
	if typePart != strings.TrimSpace(typePart) {
		return 0, "", 0, fmt.Errorf("некорректный формат данных")
	}
	if durationPart != strings.TrimSpace(durationPart) {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}

	//Преобразование steps (шаги) в int (целочисленная переменная).
	steps, err := strconv.Atoi(stepsPart)
	if steps <= 0 || err != nil {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов")
	}

	//Преобразование строкового значения продолжительности в time.Duration.
	duration, err := time.ParseDuration(durationPart)
	if duration <= 0 || err != nil {
		return 0, "", 0, fmt.Errorf("некорректная продолжительность")
	}

	//Проверка вида тренировки (либо бег, либо ходьба).
	if typePart != "Бег" && typePart != "Ходьба" {
		return 0, "", 0, fmt.Errorf("неизвестный тип тренировки")
	}

	return steps, typePart, duration, nil
}

// distance рассчитывает дистанцию в километрах, которую прошёл человек.
func distance(steps int, height float64) float64 {
	//
	//Проверка корректности передаваемых значений в функцию.
	if steps <= 0 || height <= 0 {
		return 0
	}
	//Формула: расчет длины шага с учетом роста человека.
	step := stepLengthCoefficient * height
	return float64(steps) * step / mInKm
}

// meanSpeed рассчитывает среднюю скорость в км/ч.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	//
	//Проверка корректности передаваемых в функцию данных.
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	distanceInKm := distance(steps, height)

	hours := duration.Hours()
	if hours <= 0 {
		return 0
	}

	return distanceInKm / hours
}

// TrainingInfo основной публичный метод пакета.
// Он:
// 1. Парсит строку тренировки,
// 2. Проверяет корректность параметров пользователя,
// 3. Считывает дистанцию,
// 4. Считывает среднюю скорость,
// 5. Считывает количество калорий (в зависимости от вида тренировки)
// 6. Возвращает отформатированный отчет.
func TrainingInfo(data string, weight, height float64) (string, error) {
	//
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}

	if weight <= 0 || height <= 0 {
		return "", fmt.Errorf("некорректные параметры пользователя")
	}

	distanceInKm := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	var calories float64
	//В зависимости от вида тренировки выбирается формула расчета калорий-.
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	//Возвращаем строго заданный формат строки (указан в задании)
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), distanceInKm, speed, calories), nil
}

// RunningSpentCalories рассчитывает количество калорий
// затраченных во время бега.
// Формула:
// ккал = вес * скорость * время(мин) / 60
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//
	//Проверка корректности передаваемых в функцию данных.
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	speed := meanSpeed(steps, height, duration) // км/ч.
	durationInMinutes := duration.Minutes()

	if durationInMinutes <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность")
	}

	return weight * speed * durationInMinutes / minInH, nil
}

// WalkingSpentCalories рассчитывает количество калорий
// затраченных во время ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: СДЕЛАЛ
	//Проверка корректности передаваемых в функцию данных.
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные данные")
	}

	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	if durationInMinutes <= 0 {
		return 0, fmt.Errorf("некорректная продолжительность")
	}

	return walkingCaloriesCoefficient * (weight * speed * durationInMinutes / minInH), nil
}
