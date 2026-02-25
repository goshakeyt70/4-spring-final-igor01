package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

// parsePackage разбирает строку на 2-е части: число, время.
// А затем возвращает эти данные для дальнего использования.
// Возвращает:
// - количество шагов (int)
// - длительность (time.Duration)
// - ошибку, если данные не корректны.
func parsePackage(data string) (int, time.Duration, error) {
	//
	//разбираем строку по запятой.
	parts := strings.Split(data, ",")

	//Проверка условия: должно быть 2 части.
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("некорректный формат данных")
	}

	stepsPart := parts[0]
	durationPart := parts[1]

	//Пустые значание - это ошибка.
	if stepsPart == "" || durationPart == "" {
		return 0, 0, fmt.Errorf("некорректный формат данных")
	}

	//По требованию тестов:
	//если есть пробелы в начале/конце - это ошибка
	if stepsPart != strings.TrimSpace(stepsPart) {
		return 0, 0, fmt.Errorf("некорректное количество шагов")
	}
	if durationPart != strings.TrimSpace(durationPart) {
		return 0, 0, fmt.Errorf("некорректная продолжительность")
	}

	//Преобразование steps (шаги) в int (целочисленная переменная).
	steps, err := strconv.Atoi(stepsPart)
	if steps <= 0 || err != nil {
		return 0, 0, fmt.Errorf("некорректное количество шагов")
	}

	//Парсим длительность активности
	duration, err := time.ParseDuration(durationPart)
	if duration <= 0 || err != nil {
		return 0, 0, fmt.Errorf("некорректная продолжительность")
	}
	return steps, duration, nil
}

// DayActionInfo - основная метод для обработки одной записи
// дневной активности.
// На вход принимает:
// - строку формата "<шаги>,<длительность>"
// - вес пользователя
// - рост пользователя.
// Возвращает:
// - отформатированную строку с результатом
// - в противном случае пустую строку, если ошибка.
func DayActionInfo(data string, weight, height float64) string {
	//
	//Парсим входную строку
	steps, duration, err := parsePackage(data)

	//Проверяем входные данные, если данные некорректны -
	//логируем ошибку и возвращаем пустую строку.
	if err != nil {
		log.Printf("ошибка данных дневной активностиЖ %v", err)
	}

	//Расчет дистанции:
	//Формула:
	//шаги * длина шага / 1000
	distanceInKm := float64(steps) * stepLength / mInKm

	//Для расчёта калорий используем функцию из пакета spentcalories.
	//По условию задания, в дневной активности всегда используется формула ходьбы
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	//Если произошла ошибка при расчёте калорий -
	// логируем ошибку и возращаем пустую строку.
	if err != nil {
		log.Printf("ошибка расчёта количества калорий дневной активности: %v", err)
		return ""
	}

	//Формируем итоговую строку в строго заданном формате.
	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceInKm, calories,
	)
}
