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

var UsersMap map[string]*User

// //////////////////////////////////////////////////////////////////////////////
func newUser(name string, secondName string, age int) *User {
	return &User{
		name:       name,
		secondName: secondName,
		age:        age,
	}

}

func createUser() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Введите данные для нового пользователя в формате: имя, фамилия, возраст")
	scanner.Scan()
	dataUser := strings.Fields(scanner.Text())

	age, err := strconv.Atoi(dataUser[2])
	if err != nil {
		fmt.Println("Ошибка перевода строки в число")
		return
	}

	appendUser := newUser(dataUser[0], dataUser[1], age)
	UsersMap[dataUser[0]] = appendUser

}

func avgScores() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("-------------\nВведите имя чьи оценки вы хотите получить\n------------------")
	scanner.Scan()
	dataUser := scanner.Text()

	var totalScore float64
	for _, oneScore := range UsersMap[dataUser].scores {
		totalScore += oneScore
	}
	length := float64(len(UsersMap[dataUser].scores))

	fmt.Println(totalScore/length, "\n\n------------------")
}

func addScore() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Напишите имя того кому поставить оценку:")
	scanner.Scan() // Дожидается ввода имени
	sName := scanner.Text()

	fmt.Println("Введите оценки через пробел")
	scanner.Scan()

	scoresData := strings.Fields(scanner.Text())

	for _, v := range scoresData {
		value, err := strconv.ParseFloat(v, 64)

		if err != nil {
			fmt.Println("Ошибка преобразовани/сканирования")
		}

		UsersMap[sName].scores = append(UsersMap[sName].scores, value)
	}
	fmt.Println(UsersMap[sName].scores)
}

func listUsers() {
	for i, v := range UsersMap {
		fmt.Println(i, v.scores)
	}
}

// //////////////////////////////////////////////////////////////////
func main() {
	////Инициализация Мапы
	UsersMap = make(map[string]*User)

	UsersMap["Алексей"] = newUser("Алексей", "Павлович", 22)

	UsersMap["Алексей"].scores = append(UsersMap["Алексей"].scores, 2, 4, 6, 7)

MainLoop:
	for {

		scanner := bufio.NewScanner(os.Stdin)

		fmt.Println("Список команд:\n1)add [имя] [оценка]\n2)list - отобразить спиоск студентов и их оценки\n3)avg [имя] - средняя оценка\n4)create-создать пользователя\n5)exit-выход")

		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода!")
			return
		}

		text := scanner.Text()

		userInput := strings.Fields(text)

		fmt.Println(userInput)

		switch userInput[0] {
		case "create":
			createUser()
		case "list":
			listUsers()
		case "avg":
			avgScores()
		case "add":
			addScore()
		case "exit":
			break MainLoop

		}
	}

}
