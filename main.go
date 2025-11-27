package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

var alphabet = []rune("АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ")

func getCharIndex(char rune) int {
	for i, r := range alphabet {
		if r == char {
			return i
		}
	}
	return -1
}

func prepareText(text string) string {

	replacer := strings.NewReplacer(
		".", "ТЧК",
		",", "ЗПТ",
		"!", "ВСКЗН",
		"?", "ВПСЗН",
		";", "ТЧКЗП",
		":", "ДВТЧ",
		"-", "ТИРЕ",
	)
	text = replacer.Replace(text)

	var cleanBuilder strings.Builder
	for _, r := range strings.ToUpper(text) {
		if getCharIndex(r) != -1 {
			cleanBuilder.WriteRune(r)
		}
	}
	return cleanBuilder.String()
}

func caesarEncrypt(text string, shift int) string {
	var result strings.Builder
	runes := []rune(text)

	for _, r := range runes {
		idx := getCharIndex(r)
		newIdx := (idx + shift) % len(alphabet)
		result.WriteRune(alphabet[newIdx])
	}
	return result.String()
}

// Структура для хранения столбца
type Column struct {
	HeaderChar rune   // Буква ключа
	OriginalID int    // Исходный индекс
	Rows       []rune // Содержимое столбца
}

func transpositionEncrypt(text string, keyWord string) string {
	keyRunes := []rune(strings.ToUpper(keyWord))
	textRunes := []rune(text)
	colsCount := len(keyRunes)

	// Вычисляем количество строк
	rowsCount := (len(textRunes) + colsCount - 1) / colsCount

	grid := make([][]rune, rowsCount)
	textIdx := 0

	// Заполняем матрицу построчно
	for r := 0; r < rowsCount; r++ {
		grid[r] = make([]rune, colsCount)
		for c := 0; c < colsCount; c++ {
			if textIdx < len(textRunes) {
				grid[r][c] = textRunes[textIdx]
				textIdx++
			} else {
				grid[r][c] = '-' // Заполнитель пустоты
			}
		}
	}

	// --- ВИЗУАЛИЗАЦИЯ ТАБЛИЦЫ ---
	fmt.Println("\n--- Таблица  ---")
	// Шапка
	for _, k := range keyRunes {
		fmt.Printf("| %c ", k)
	}
	fmt.Println("|")

	for range keyRunes {
		fmt.Print("----")
	}
	fmt.Println("-")
	// Тело таблицы
	for r := 0; r < rowsCount; r++ {
		for c := 0; c < colsCount; c++ {
			fmt.Printf("| %c ", grid[r][c])
		}
		fmt.Println("|")
	}
	fmt.Println("----------------------------------------------")

	// Формируем столбцы для сортировки
	columns := make([]Column, colsCount)
	for c := 0; c < colsCount; c++ {
		columns[c] = Column{
			HeaderChar: keyRunes[c],
			OriginalID: c,
			Rows:       make([]rune, rowsCount),
		}
		for r := 0; r < rowsCount; r++ {
			columns[c].Rows[r] = grid[r][c]
		}
	}

	// Сортируем столбцы по алфавиту буквы ключа
	sort.SliceStable(columns, func(i, j int) bool {
		return getCharIndex(columns[i].HeaderChar) < getCharIndex(columns[j].HeaderChar)
	})

	// Собираем результат, считывая столбцы по порядку их сортировки
	var finalResult strings.Builder
	for _, col := range columns {
		for _, r := range col.Rows {
			if r != '-' {
				finalResult.WriteRune(r)
			}
		}
	}

	return finalResult.String()
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Введите фразу на русском языке:")

	// Чтение ввода
	phrase, _ := reader.ReadString('\n')
	phrase = strings.TrimSpace(phrase)

	cleanText := prepareText(phrase)
	fmt.Printf("\nПосле замены знаков и очистки:\n%s\n", cleanText)

	if len(cleanText) == 0 {
		fmt.Println("Ошибка: нет русских букв для шифрования.")
		return
	}

	// 2. Шифр Цезаря (+6)
	caesarText := caesarEncrypt(cleanText, 6)
	fmt.Printf("\nПосле шифра Цезаря (сдвиг +6):\n%s\n", caesarText)

	// 3. Перестановка по ключу честь
	key := "ЧЕСТЬ"
	finalCipher := transpositionEncrypt(caesarText, key)

	fmt.Printf("\nИТОГОВЫЙ РЕЗУЛЬТАТ:\n%s\n", finalCipher)
}
