package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

const shellTypeCommandString string = "a shell builtin"

var commandsMap = map[string]string{"exit": shellTypeCommandString, "echo": shellTypeCommandString, "type": shellTypeCommandString}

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

func getDirFromPATH() (dirs []string) {
	path := os.Getenv("PATH")
	// fmt.Println("PATH: ", path)
	if path == "" {
		return []string{}
	}

	return strings.Split(path, string(os.PathListSeparator))
}

func isExecutable(name string) (isArgumentExecutable bool, path string) {
	dirs := getDirFromPATH()
	if len(dirs) == 0 {
		return false, ""
	}

	for _, dir := range dirs {
		fullPath := filepath.Join(dir, name)
		fileInfo, err := os.Stat(fullPath)

		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if fileInfo.IsDir() {
			continue
		}

		if fileInfo.Mode().Perm()&0111 != 0 {
			return true, fullPath
		}
	}

	return false, ""
}

func (c *cmnd) typeFunc() {
	if len(c.arguments) == 0 {
		fmt.Printf("\n")
		return
	}

	for i := 0; i < len(c.arguments); i++ {
		name := c.arguments[i]

		value, exists := commandsMap[name]

		if !exists {
			if isArgumentExecutable, path := isExecutable(name); isArgumentExecutable {
				fmt.Fprintf(os.Stdout, "%s is %s\n", name, path)
				continue
			}

			fmt.Fprintf(os.Stdout, "%s: not found\n", name)
			continue
		}

		fmt.Fprintf(os.Stdout, "%s is %s\n", name, value)

	}

}

func executor(c *cmnd) {
	switch c.name {
	case "echo":
		c.echo()
		return
	case "type":
		c.typeFunc()
		return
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
