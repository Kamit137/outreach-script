package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	inputFile := "input.csv"
	outputFile := "output.csv"

	// Проверяем наличие API-ключа
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		log.Fatal("Установите переменную окружения ANTHROPIC_API_KEY")
	}

	// Читаем входной CSV
	records, err := readCSV(inputFile)
	if err != nil {
		log.Fatalf("Ошибка чтения %s: %v", inputFile, err)
	}

	if len(records) < 2 {
		log.Fatal("CSV пустой или содержит только заголовок")
	}

	// Определяем индексы столбцов из заголовка
	header := records[0]
	colIdx := mapColumns(header)

	nameIdx, ok := colIdx["Компания"]
	if !ok {
		log.Fatal("Столбец 'Компания' не найден в CSV")
	}
	siteIdx, ok := colIdx["Сайт"]
	if !ok {
		log.Fatal("Столбец 'Сайт' не найден в CSV")
	}

	// Добавляем столбец "Персонализация" в заголовок, если его нет
	_, hasPersonal := colIdx["Персонализация"]
	if !hasPersonal {
		header = append(header, "Персонализация")
	}
	personalIdx := len(header) - 1

	// Обрабатываем каждую строку
	result := [][]string{header}
	for i, row := range records[1:] {
		company := getField(row, nameIdx)
		site := getField(row, siteIdx)

		fmt.Printf("[%d/%d] Обрабатываем: %s (%s)\n", i+1, len(records)-1, company, site)

		// Получаем текст с сайта
		siteText := fetchSiteText(site)

		// Генерируем персонализацию через Claude API
		personalization := generatePersonalization(company, site, siteText, apiKey)

		// Записываем результат в строку
		row = ensureLength(row, personalIdx+1)
		row[personalIdx] = personalization
		result = append(result, row)

		// Пауза между запросами (уважаем сайты и API rate limits)
		time.Sleep(1500 * time.Millisecond)
	}

	// Сохраняем результат
	if err := writeCSV(outputFile, result); err != nil {
		log.Fatalf("Ошибка записи %s: %v", outputFile, err)
	}

	fmt.Printf("\n✅ Готово! Результат сохранён в %s\n", outputFile)
}

// mapColumns возвращает map[название_столбца]индекс
func mapColumns(header []string) map[string]int {
	m := make(map[string]int, len(header))
	for i, col := range header {
		m[col] = i
	}
	return m
}

// getField безопасно возвращает значение по индексу
func getField(row []string, idx int) string {
	if idx < len(row) {
		return row[idx]
	}
	return ""
}

// ensureLength расширяет слайс до нужной длины
func ensureLength(row []string, length int) []string {
	for len(row) < length {
		row = append(row, "")
	}
	return row
}

// readCSV читает CSV-файл и возвращает все строки
func readCSV(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.LazyQuotes = true
	r.TrimLeadingSpace = true
	return r.ReadAll()
}

// writeCSV сохраняет строки в CSV-файл
func writeCSV(path string, records [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()
	return w.WriteAll(records)
}
