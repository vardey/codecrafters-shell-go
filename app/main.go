package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/term"
)

const shellBuiltinTypeCommandString string = "a shell builtin"

var commandsMap = map[string]string{"exit": shellBuiltinTypeCommandString, "echo": shellBuiltinTypeCommandString,
	"type": shellBuiltinTypeCommandString, "pwd": shellBuiltinTypeCommandString, "cd": shellBuiltinTypeCommandString}

type TrieNode struct {
	children [26]*TrieNode
	end      bool
}

var rootNode = &TrieNode{}

var pathDirs = getDirFromPATH()
var executables = make(map[string]string, 0)

func dfsTrie(current *TrieNode, buf []rune, words *[]string) {

	if current.end {
		*words = append(*words, string(buf))
	}

	for r, child := range current.children {
		// skip empty slots of the array
		if child != nil {

			buf = append(buf, rune(r+'a'))
			dfsTrie(child, buf, words)
			buf = buf[:len(buf)-1]
		}
	}
}

func searchTrie(word string, currentNode *TrieNode) []string {

	for _, r := range word {
		idx := r - 'a'
		node := currentNode.children[idx]

		if node == nil {
			return nil
		}
		currentNode = node
	}

	var words []string
	buffer := make([]rune, 0, 100) // assuming len of longest string is 100
	for _, r := range word {
		buffer = append(buffer, r)
	}

	dfsTrie(currentNode, buffer, &words)
	return words
}

func buildExecutablesMapFromPath() {
	for _, dir := range pathDirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			// log.Printf("Warning: Skipping directory %s due to error: %v", dir, err)
			continue
		}
		for _, entry := range entries {
			isCmndExecutable := isExecutable(entry)
			if isCmndExecutable {
				if _, exists := executables[entry.Name()]; !exists {
					executables[entry.Name()] = filepath.Join(dir, entry.Name())
				}
			}
		}
	}

	for cmd := range commandsMap {
		_, exists := executables[cmd]
		if !exists {
			executables[cmd] = ""
		}
	}
}

func buildTrie() {
	buildExecutablesMapFromPath()
	for cmd := range commandsMap {
		insertWord(cmd, rootNode)
	}
}

func insertWord(word string, root *TrieNode) {
	current := root
	for _, r := range word {
		node := current.children[r-'a']

		if node == nil {
			node = &TrieNode{}
			current.children[r-'a'] = node
		}

		current = node
	}
	current.end = true
}

var charEscapableInDquotes = map[rune]int{'`': 1, '\\': 1, '"': 1, '$': 1, '\n': 1}

type redirectOptns struct {
	redirectOperatorIdx  int
	redirectStdErrToFile bool
	appendStdout         bool
	appendStdErr         bool
}

type cmnd struct {
	name         string
	arguments    []string
	isExecutable bool
	fullPath     string
	redirect     redirectOptns
}

func exit() {
	os.Exit(0)
}

func readFromTerminalRaw() (command string) {
	commandBytes := make([]byte, 0)

	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	b := make([]byte, 1)

	for {
		os.Stdin.Read(b)
		char := b[0]

		switch char {
		case '\x03':
			term.Restore(int(os.Stdin.Fd()), oldState)
			os.Exit(0)
		case '\t': //TAB
			prefix := string(commandBytes)
			words := searchTrie(prefix, rootNode)
			// fmt.Println("received words", words, string(commandBytes))
			if len(words) > 0 {

				for _, word := range words {
					suffix := word[len(prefix):] + " "
					fmt.Printf("%s", suffix)
					commandBytes = append(commandBytes, []byte(suffix)...)
				}
			} else {
				fmt.Print("\a")
			}

		case '\r', '\n': //ENTER
			fmt.Print(string("\r\n"))
			commandBytes = append(commandBytes, char)
			return string(commandBytes)
		default:
			fmt.Print(string(char))
			commandBytes = append(commandBytes, char)
		}
	}
}

/*
	func readFromTerminal() (command string) {
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error reading input:", err)
			os.Exit(1)
		}
		return command
	}
*/

func isValidCommand(command string) bool {
	_, exists := commandsMap[command]
	return exists
}

func sanitiseInput(argumentString string) []string {
	arguments := make([]string, 0)
	chars := make([]rune, 0)

	squote := false
	dquote := false
	escape := false
	stdErrIsFile := false

	i := 0
	for i < len(argumentString) {
		r := rune(argumentString[i])
		// the character right after the escape char need to be added
		if escape {
			escape = false // since the escape character isn't a pair we need to make it false explicitly
			chars = append(chars, r)
			i++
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
				i++
				continue
			}

			if dquote {
				escape = false
				_, exists := charEscapableInDquotes[rune(argumentString[i+1])]
				if (i+1) < len(argumentString) && exists {
					escape = true
					i++
					continue
				}
				chars = append(chars, r)
				i++
				continue
			}
			escape = true
		case '1', '2':
			if !squote && !dquote {
				//let case '>' handle this
				if len(argumentString) > (i+1) && rune(argumentString[i+1]) == '>' {
					if len(argumentString) > (i+2) && rune(argumentString[i+2]) == '>' {

						if len(chars) > 0 {
							arguments = append(arguments, string(chars))
							chars = chars[:0]
						}

						appendStr := ">>"
						if r == '2' {
							appendStr = "2>>"
						}
						arguments = append(arguments, appendStr)

						i += 3
						continue
					}
					if r == '2' {
						stdErrIsFile = true
					}
					i++
					continue
				}
				chars = append(chars, r)
			} else {
				chars = append(chars, r)
			}
		case '>':
			// redirection
			if !squote && !dquote {
				if len(chars) > 0 {
					arguments = append(arguments, string(chars))
					chars = chars[:0]
				}
				if len(argumentString) > (i+1) && rune(argumentString[i+1]) == '>' {
					arguments = append(arguments, ">>")
					i += 2
					continue
				} else {
					if stdErrIsFile {
						stdErrIsFile = false
						arguments = append(arguments, "2>")
					} else {
						arguments = append(arguments, ">")
					}
				}
			} else {
				chars = append(chars, r)
			}

		default:
			chars = append(chars, r)
		}

		i++
	}

	if len(chars) > 0 {
		arguments = append(arguments, string(chars))

	}
	return arguments

}

func getCommand(input string) (cmd string, arguments []string, isValid bool) {
	if len(input) <= 1 {
		return input, nil, false
	}
	text := strings.TrimSuffix(input, "\n")
	// command, args, isCut := strings.Cut(, " ")
	//words := strings.Fields(text)

	if len(text) == 0 {
		return text, []string{}, false
	}

	// if !isCut {
	// 	return command, []string{}, isValidCommand(command)
	// }
	// fmt.Println("my input: ", text)
	sanitisedInput := sanitiseInput(text)
	command := sanitisedInput[0]
	arguments = sanitisedInput[1:]
	// args = sanitiseInput(args)
	return command, arguments, isValidCommand(command)
}

func (c *cmnd) echo() {
	redirectIdx := c.redirect.redirectOperatorIdx

	if redirectIdx != -1 {
		isOpenFileFlagAppend := c.redirect.appendStdout || c.redirect.appendStdErr
		isStdErrFile := c.redirect.redirectStdErrToFile || c.redirect.appendStdErr
		openFileFlag := os.O_WRONLY

		if isOpenFileFlagAppend {
			openFileFlag |= os.O_APPEND
		}

		data := c.arguments[:redirectIdx]
		data = append(data, "\n")
		content := []byte(strings.Join(data, " "))

		if isStdErrFile {
			output := strings.Join(data, " ")
			fmt.Fprintf(os.Stdout, "%s", output)
			content = content[:0]
		}

		writeToFile(strings.Join(c.arguments[redirectIdx+1:], ""), content, openFileFlag)
		return
	}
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

func isExecutable(dirEntry os.DirEntry) (isCmndExecutable bool) {
	fileInfo, err := dirEntry.Info()

	if err != nil {
		return false
	}

	if !fileInfo.Mode().IsRegular() {
		return false
	}

	if fileInfo.Mode().Perm()&0111 != 0 {
		return true
	}

	return false
}

func isCommandExecutable(name string) (isArgumentExecutable bool, path string) {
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

	// the following code needs to be optimised
	for i := 0; i < len(c.arguments); i++ {
		name := c.arguments[i]

		value, exists := commandsMap[name]

		if !exists {
			if isArgumentExecutable, path := isCommandExecutable(name); isArgumentExecutable {
				fmt.Fprintf(os.Stdout, "%s is %s\n", name, path)
				continue
			}

			fmt.Fprintf(os.Stdout, "%s: not found\n", name)
			continue
		}

		fmt.Fprintf(os.Stdout, "%s is %s\n", name, value)
	}
}

func writeToFile(path string, content []byte, openFileFlag int) {

	file, err := os.OpenFile(path, openFileFlag|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()
	_, err = file.Write(content)
	if err != nil {
		log.Fatalf("failed to write file: %s", err)
	}

}

func (c *cmnd) execute() {
	args := c.arguments
	stdOut := os.Stdout
	stdErr := os.Stderr

	redirectIdx := c.redirect.redirectOperatorIdx

	if redirectIdx != -1 {
		isOpenFileFlagAppend := c.redirect.appendStdout || c.redirect.appendStdErr
		isStdErrFile := c.redirect.redirectStdErrToFile || c.redirect.appendStdErr
		args = c.arguments[:redirectIdx]
		file := strings.Join(c.arguments[redirectIdx+1:], "")
		openFileFlag := os.O_WRONLY

		if isOpenFileFlagAppend {
			openFileFlag |= os.O_APPEND
		}

		f, err := os.OpenFile(file, openFileFlag|os.O_CREATE, 0644)
		if err != nil {
			log.Fatalf("err creating file %s", err)
		}
		defer f.Close()
		stdOut = f
		if isStdErrFile {
			stdErr = f
			stdOut = os.Stdout
		}
	}

	cmd := exec.Command(c.name, args...)
	cmd.Stderr = stdErr
	cmd.Stdout = stdOut
	_ = cmd.Run()
	// if err != nil {
	// 	log.Fatalf("err running cmnd: %s, %s", c.name, err)
	// }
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

func getRedirectOptions(arguments []string) *redirectOptns {
	redirectOperatorIdx := -1
	redirectStdErrToFile := false
	appendStdOut := false
	appendStdErr := false

	if idx := slices.Index(arguments, ">"); idx != -1 {
		redirectOperatorIdx = idx
	} else if idx := slices.Index(arguments, "2>"); idx != -1 {
		redirectOperatorIdx = idx
		redirectStdErrToFile = true
	} else if idx := slices.Index(arguments, ">>"); idx != -1 {
		redirectOperatorIdx = idx
		appendStdOut = true
	} else if idx := slices.Index(arguments, "2>>"); idx != -1 {
		redirectOperatorIdx = idx
		appendStdErr = true
	}

	return &redirectOptns{
		redirectOperatorIdx:  redirectOperatorIdx,
		redirectStdErrToFile: redirectStdErrToFile,
		appendStdout:         appendStdOut,
		appendStdErr:         appendStdErr,
	}
}

func newCmnd(name string, arguments []string, isExecutable bool, fullPath string, redirect *redirectOptns) *cmnd {
	return &cmnd{
		name:         strings.TrimSpace(name),
		arguments:    arguments,
		isExecutable: isExecutable,
		fullPath:     fullPath,
		redirect:     *redirect,
	}
}

func shell() {

	for {

		fmt.Fprint(os.Stdout, "$ ")

		text := readFromTerminalRaw()

		if len(text) == 0 {
			log.Fatal("no input captured")
		}

		cmd, arguments, isValid := getCommand(text)

		fullPath, isCmndExecutable := executables[cmd]

		if cmd == "exit" {
			exit()
		}

		if !isValid && !isCmndExecutable {
			fmt.Fprintf(os.Stdout, "%s: command not found\n", cmd)
			continue
		}

		redirect := getRedirectOptions(arguments)

		cmnd := newCmnd(cmd, arguments, isCmndExecutable, fullPath, redirect)

		executor(cmnd)

	}
}

func main() {
	buildTrie()
	// keys := maps.Keys(executables)
	// for k := range keys {
	// 	fmt.Println("building trie finished", k)
	// }

	shell()
}
