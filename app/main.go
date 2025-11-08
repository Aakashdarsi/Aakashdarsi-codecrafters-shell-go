package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

var globalargv = []string{
	"echo",
	"exit",
	"type",
}

func main() {
	for {
		_, err := fmt.Fprint(os.Stdout, "$ ")
		if err != nil {
			return
		}
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatal(err)
		} else {
			var argv = strings.Split(command[:len(command)-1], " ")
			if len(argv) == 0 {
				continue
			}
			cmd := argv[0]
			switch cmd {
			case "exit":

				statusCode := argv[1]
				escapeCommand(statusCode)
			case "echo":
				echoCommand(argv[1:])
			case "type":
				typeCommand(argv[1])
			default:
				defaultCommand(argv)
			}

		}
	}
}
func isRecognizedCommand(command string) bool {
	for _, cmd := range globalargv {
		if command == cmd {
			return true
		}
	}
	return false
}

func echoCommand(argv []string) {
	fmt.Println(strings.Join(argv, " "))
}

func executablePermissionChecker(path string) bool {
	info, _ := os.Stat(path)
	mode := info.Mode()
	checkExecution := mode&0100 != 0
	return checkExecution
}

func escapeCommand(statusCode string) {
	if statusCode == "0" {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func defaultCommand(argv []string) {
	fullCommand := strings.Join(argv, " ")
	fmt.Printf("%s: command not found\n", fullCommand)
}

func typeCommand(argv string) {
	if isRecognizedCommand(argv) {
		fmt.Printf("%s is a shell builtin\n", argv)
		return
	}
	if file, exists := findBinInPath(argv); exists {
		_, err := fmt.Fprintf(os.Stdout, "%s is /bin/%s\n", argv, argv)
		if err != nil {

		}
		return
	}
	fmt.Fprintf(os.Stdout, "%s: not found\n", argv)
}

func findBinInPath(bin string) (string, bool) {
	paths := os.Getenv("PATH")
	for _, path := range strings.Split(paths, ":") {
		file := path + "/" + bin
		if _, err := os.Stat(file); err != nil {
			return file, true
		}

	}
	return "", false
}
