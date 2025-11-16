package main

import (
	"fmt"
	"os"
	"os/exec"
	"time"
)

func clearScreen() {
	var cmd *exec.Cmd

	cmd = exec.Command("cmd", "/c", "cls")

	cmd.Stdout = os.Stdout
	cmd.Run()
}

func main() {

	var symbols = []string{"—", "\\", "|", "/"}

	for {
		for _, symbol := range symbols {
			fmt.Println("\t Я думаю, подожди:", symbol)
			time.Sleep(100 * time.Millisecond)
			clearScreen()
		}
	}
}
