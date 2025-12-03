package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" and "os" imports in stage 1 (feel free to remove this!)
var _ = fmt.Fprint
var _ = os.Stdout

const shellBuiltinTypeCommandString string = "a shell builtin"

var commandsMap = map[string]string{"exit": shellBuiltinTypeCommandString, "echo": shellBuiltinTypeCommandString,
	"type": shellBuiltinTypeCommandString, "pwd": shellBuiltinTypeCommandString, "cd": shellBuiltinTypeCommandString}

var charEscapableInDquotes = map[rune]int{'`': 1, '\\': 1, '"': 1, '$': 1, '\n': 1}

type cmnd struct {
	name         string
	arguments    []string
	isExecutable bool
	fullPath     string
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

func sanitiseCmnd(cmndString string) string {
	arr := sanitiseArgs(cmndString)
	return strings.Join(arr, " ")
}

func sanitiseArgs(argumentString string) []string {
	arguments := make([]string, 0)
	chars := make([]rune, 0)
	squote := false
	dquote := false
	escape := false

	for i, r := range argumentString {

		// the character right after the escape char need to be added
		if escape {
			escape = false // since the escape character isn't a pair we need to make it false explicitly
			chars = append(chars, r)
			continue
		}

		switch r {
		case ' ':
			if squote || dquote {
				chars = append(chars, r)
			} else {
				if len(chars) > 0 {
					arguments = append(arguments, string(chars))
					chars = chars[:0]
				}
			}
		case '\'':
			if !dquote {
				squote = !squote
			} else {
				chars = append(chars, r)
			}
		case '"':
			if !squote {
				dquote = !dquote
			} else {
				chars = append(chars, r)
			}
		case '\\':
			if squote {
				chars = append(chars, r)
				continue
			}

			if dquote {
				escape = false
				_, exists := charEscapableInDquotes[rune(argumentString[i+1])]
				if (i+1) < len(argumentString) && exists {
					escape = true
					continue
				}
				chars = append(chars, r)
				continue
			}
			escape = true

		default:
			chars = append(chars, r)
		}
	}

	if len(chars) > 0 {
		arguments = append(arguments, string(chars))

	}
	return arguments

}

func getCommand(text string) (cmd string, arguments []string, isValid bool) {
	if len(text) <= 1 {
		return text, nil, false
	}

	command, args, isCut := strings.Cut(strings.TrimSuffix(text, "\n"), " ")
	//words := strings.Fields(text)

	if len(command) == 0 {
		return command, []string{}, false
	}

	if !isCut {
		return command, []string{}, isValidCommand(command)
	}

	arguments = sanitiseArgs(args)
	command = sanitiseCmnd(command)
	// args = sanitiseArgs(args)
	return command, arguments, isValidCommand(command)
}

func (c *cmnd) echo() {
	output := strings.Join(c.arguments, " ")
	fmt.Fprintf(os.Stdout, "%s\n", output)
}

func getDirFromENV(env string) (dirs []string) {
	path := os.Getenv(env)
	// fmt.Println("PATH: ", path)
	if path == "" {
		return []string{}
	}

	return strings.Split(path, string(os.PathListSeparator))
}

func getDirFromHOME() string {
	dirs := getDirFromENV("HOME")
	if len(dirs) == 0 {
		log.Fatal("err reading HOME dir")
	}
	return dirs[0]
}

func getDirFromPATH() (dirs []string) {
	return getDirFromENV("PATH")
}

func isExecutable(name string) (isCmndExecutable bool, path string) {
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

func (c *cmnd) execute() {
	cmd := exec.Command(c.name, c.arguments...)
	output, err := cmd.CombinedOutput()
	fmt.Printf("%s", string(output))
	if err != nil {
		log.Fatalf("failed to run %s with %s", c.name, strings.Join(c.arguments, " "))
	}
}

func (c *cmnd) pwd() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal("err reading current dir: ", err)
	}
	fmt.Fprintf(os.Stdout, "%s\n", dir)
}

func (c *cmnd) cd() {
	if len(c.arguments) == 0 {
		return
	}

	if len(c.arguments) > 1 {
		fmt.Fprintf(os.Stdout, "cd: too many arguments\n")
		return
	}

	targetDir := c.arguments[0]
	if targetDir == "~" {
		targetDir = getDirFromHOME()
	}

	err := os.Chdir(targetDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Fprintf(os.Stdout, "cd: %s: No such file or directory\n", c.arguments[0])
			return
		}
		log.Fatalf("err changing dir: %s", err)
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
	case "pwd":
		c.pwd()
		return
	case "cd":
		c.cd()
		return
	default:
		// run executable with args
		c.execute()
		return
	}
}

func newCmnd(name string, arguments []string, isExecutable bool, fullPath string) *cmnd {
	return &cmnd{
		name:         name,
		arguments:    arguments,
		isExecutable: isExecutable,
		fullPath:     fullPath,
	}
}

func shell() {
	for {

		fmt.Fprint(os.Stdout, "$ ")

		text := readFromTerminal()

		if len(text) < 1 {
			log.Fatal("no input captured")
		}

		cmd, arguments, isValid := getCommand(text)

		isCmndExecutable, fullPath := isExecutable(cmd)

		if cmd == "exit" {
			exit()
		}

		if !isValid && !isCmndExecutable {

			fmt.Fprintf(os.Stdout, "%s: command not found\n", cmd)
			continue
		}

		cmnd := newCmnd(cmd, arguments, isCmndExecutable, fullPath)

		executor(cmnd)

	}
}

func main() {
	shell()
}
