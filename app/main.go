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

var commandsMap = map[string]int{"exit": 1, "echo": 1}

type cmnd struct {
	name      string
	arguments []string
}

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

func getCommand(text string) (cmd string, arguments []string, isValid bool) {
	if len(text) <= 1 {
		return text, nil, false
	}

	words := strings.Fields(text)

	if len(words) == 0 {
		return "", nil, false
	}

	return words[0], words[1:], isValidCommand(words[0])
}

func (c *cmnd) echo() {
	output := strings.Join(c.arguments, " ")
	fmt.Fprintf(os.Stdout, "%s\n", output)
}

func executor(c *cmnd) {
	switch c.name {
	case "echo":
		c.echo()
	}
}

func newCmnd(name string, arguments []string) *cmnd {
	return &cmnd{
		name:      name,
		arguments: arguments,
	}
}

func main() {

	for {

		fmt.Fprint(os.Stdout, "$ ")

		text := readFromTerminal()

		if len(text) < 1 {
			log.Fatal("no input captured")
		}

		cmd, arguments, isValid := getCommand(text)

		if cmd == "exit" {
			exit()
		}

		if !isValid {
			// fmt.Printf("%s command not found\n", cmd)
			fmt.Fprintf(os.Stdout, "%s: command not found\n", cmd)
		}

		cmnd := newCmnd(cmd, arguments)

		executor(cmnd)

	}

}
