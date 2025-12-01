package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type User struct {
	name       string
	secondName string
	age        int
	scores     []float64
}

// Конструктор
func newUser(name string, secondName string, age int) *User {
	return &User{
		name:       name,
		secondName: secondName,
		age:        age,
		scores:     make([]float64, 0), // Инициализируем слайс (хороший тон)
	}
}

// Принимает мапу и аргументы команды (без первого слова "create")
func createUser(users map[string]*User, args []string) {
	if len(args) < 3 {
		fmt.Println("Ошибка: формат create [Имя] [Фамилия] [Возраст]")
		return
	}

	name := args[0]
	secondName := args[1]
	ageStr := args[2]

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		fmt.Println("Ошибка: возраст должен быть числом")
		return // ПРЕРЫВАЕМ выполнение
	}

	// Проверяем, есть ли уже такой
	if _, exists := users[name]; exists {
		fmt.Println("Ошибка: пользователь уже существует")
		return
	}

	users[name] = newUser(name, secondName, age)
	fmt.Println("Пользователь создан!")
}

func addScore(users map[string]*User, args []string) {
	if len(args) < 2 {
		fmt.Println("Ошибка: формат add [Имя] [Оценка1] [Оценка2]...")
		return
	}

	name := args[0]
	// Проверяем наличие (защита от паники)
	user, ok := users[name]
	if !ok {
		fmt.Printf("Пользователь %s не найден\n", name)
		return
	}

	// Бежим по остальным аргументам (оценкам)
	for _, scoreStr := range args[1:] {
		score, err := strconv.ParseFloat(scoreStr, 64)
		if err != nil {
			fmt.Printf("Пропущено некорректное значение: %s\n", scoreStr)
			continue
		}
		user.scores = append(user.scores, score)
	}
	fmt.Println("Оценки добавлены:", user.scores)
}

func avgScores(users map[string]*User, args []string) {
	if len(args) < 1 {
		fmt.Println("Ошибка: введите имя")
		return
	}
	name := args[0]

	user, ok := users[name]
	if !ok {
		fmt.Println("Пользователь не найден")
		return
	}

	if len(user.scores) == 0 {
		fmt.Println("У пользователя нет оценок")
		return
	}

	var total float64
	for _, s := range user.scores {
		total += s
	}
	fmt.Printf("Средний балл %s: %.2f\n", name, total/float64(len(user.scores)))
}

func listUsers(users map[string]*User) {
	if len(users) == 0 {
		fmt.Println("Список пуст")
		return
	}
	for name, user := range users {
		fmt.Printf("User: %s %s, Age: %d, Scores: %v\n", name, user.secondName, user.age, user.scores)
	}
}

func main() {
	// Инициализация локальной мапы
	usersMap := make(map[string]*User)

	// Предустановленные данные для теста
	usersMap["Alex"] = newUser("Alex", "Pavlovich", 22)
	usersMap["Alex"].scores = []float64{5, 4, 3}

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("App started. Commands: create, add, avg, list, exit")

	for {
		fmt.Print("> ") // Приглашение к вводу
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		parts := strings.Fields(input)

		if len(parts) == 0 {
			continue
		}

		command := parts[0]
		args := parts[1:] // Срез аргументов (всё кроме команды)

		switch command {
		case "create":
			createUser(usersMap, args)
		case "add":
			addScore(usersMap, args)
		case "avg":
			avgScores(usersMap, args)
		case "list":
			listUsers(usersMap)
		case "exit":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown command")
		}
	}
}
