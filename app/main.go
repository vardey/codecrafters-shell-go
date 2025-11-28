package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

var commandsMap = map[string]int{"exit": 1}

func exit() {
	os.Exit(0)
}

func readFromTerminal() (command string) {
	command, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}
	return command
}

func isValidCommand(command string) bool {
	_, exists := commandsMap[command]
	return exists
}

func getCommand(text string) (cmd string, isValid bool) {
	if len(text) <= 1 {
		return text, false
	}

	words := strings.Fields(text)

	if len(words) == 0 {
		return "", false
	}

	return words[0], isValidCommand(words[0])
}

func executor(cmd string) {
	switch cmd {
	case "exit":
		exit()
	}
}

func main() {

	for {
		fmt.Fprint(os.Stdout, "$ ")
		text := readFromTerminal()
		//fmt.Printf("input: %s\n", text)
		if len(text) < 1 {
			log.Fatal("no input captured")
		}

		cmd, isValid := getCommand(text)
		//fmt.Fprintf(os.Stdout, "getCommand: %s|%t", cmd, isValid)
		if !isValid {
			// fmt.Printf("%s command not found\n", cmd)
			fmt.Fprintf(os.Stdout, "%s: command not found\n", cmd)
		}

		executor(cmd)

	}

}
