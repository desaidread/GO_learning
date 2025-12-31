package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func writeJsonData(d any, name string) error {
	name = name + ".json"
	jsonbyte, err := json.Marshal(d)
	if err != nil {
		return err
	}

	file, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(jsonbyte)
	if err != nil {
		return err
	}
	if _, err = file.WriteString("\n"); err != nil {
		return err
	}

	return nil
}

func main() {
	type user struct {
		Id   int
		Name string
	}

	user1 := user{
		Id:   1231412,
		Name: "Alexey",
	}

	users := make([]user, 0, 3)
	for i := 0; i < 4; i++ {
		users = append(users, user1)
	}

	err := writeJsonData(users, "newfile")
	if err != nil {
		exitOnError(err)
	}
}

func exitOnError(err error) {
	if err != nil {
		fmt.Print(err)
		os.Exit(1)
	}
}
