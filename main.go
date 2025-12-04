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

// //////////////////////////////////////////////////////////////////////////////
func newUser(name string, secondName string, age int) *User {
	return &User{
		name:       name,
		secondName: secondName,
		age:        age,
		scores:     make([]float64, 0),
	}

}

func createUser(users map[string]*User, dataUser []string) {
	if len(dataUser) < 3 {
		fmt.Println("НЕобходимо три значения: Имя фамилия возраст")
		return
	}

	name := dataUser[0]
	secondName := dataUser[1]
	ageStr := dataUser[2]

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		fmt.Println("Ошибка перевода строки в число")
		return
	}

	if _, exists := users[name]; exists {
		fmt.Println("Пользователь с таким никнэймом уже существует")
		return
	}

	appendUser := newUser(name, secondName, age)

	users[name] = appendUser

}

func avgScores(usersMap map[string]*User, args []string) {
	dataUser := args[0]

	var totalScore float64
	for _, oneScore := range usersMap[dataUser].scores {
		totalScore += oneScore
	}
	length := float64(len(usersMap[dataUser].scores))

	fmt.Println(totalScore/length, "\n\n------------------")
}

func addScore(usersMap map[string]*User, inputData []string) {
	if len(inputData) < 2 {
		fmt.Println("Введите имя и оценки через пробел")
		return
	}

	sName := inputData[0]

	user, ok := usersMap[sName]
	if !ok {
		fmt.Println("Пользователь не найден в списке")
		return
	} else {
		fmt.Printf("Пользователь %v найден в списке\n", user.name)
	}

	scoresData := inputData[1:]

	for _, v := range scoresData {
		value, err := strconv.ParseFloat(v, 64)

		if err != nil {
			fmt.Println("Ошибка преобразовани/сканирования")
		}

		usersMap[sName].scores = append(usersMap[sName].scores, value)
	}
	fmt.Println(usersMap[sName].scores)
}

func listUsers(usersMap map[string]*User) {
	if len(usersMap) == 0 {
		fmt.Println("Список пользователей пуст")
		return
	}
	for i, v := range usersMap {
		fmt.Println(i, v.scores)
	}
}

// //////////////////////////////////////////////////////////////////
func main() {
	////Инициализация Мапы
	usersMap := make(map[string]*User)

	usersMap["Алексей"] = newUser("Алексей", "Павлович", 22)

	usersMap["Алексей"].scores = append(usersMap["Алексей"].scores, 2, 4, 6, 7)

	scanner := bufio.NewScanner(os.Stdin)

MainLoop:
	for {

		fmt.Println("Список команд:\n1)add [имя] [оценка]\n2)list - отобразить спиоск студентов и их оценки\n3)avg [имя] - средняя оценка\n4)create-создать пользователя\n5)exit-выход")
		fmt.Print("> ")

		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода!")
			return
		}

		text := scanner.Text()

		userInput := strings.Fields(text)

		if len(userInput) == 0 {
			continue
		}

		command := userInput[0]
		args := userInput[1:]

		switch command {
		case "create":
			createUser(usersMap, args)
		case "list":
			listUsers(usersMap)
		case "avg":
			avgScores(usersMap, args)
		case "add":
			addScore(usersMap, args)
		case "exit":
			break MainLoop

		}
	}

}
