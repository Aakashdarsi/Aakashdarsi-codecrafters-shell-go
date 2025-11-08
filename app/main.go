package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

var globalCommands = []string{
	"echo",
	"exit",
	"type",
}

func isRecognizedCommand(command string) bool {
	for _, cmd := range globalCommands {
		if command == cmd {
			return true
		}
	}
	return false
}

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatal(err)
		} else {
			var commands = strings.Split(command[:len(command)-1], " ")
			if len(commands) == 0 {
				continue
			}
			cmds := commands[0]
			switch cmds {
			case "exit":
				statusCode := 0
				if len(commands) > 1 {
					if commands[1] == "1" {
						statusCode = 1
					}
				}
				os.Exit(statusCode)
			case "echo":
				content := strings.Join(commands[1:], " ")
				fmt.Println(content)
			case "type":
				if isRecognizedCommand(commands[1]) {
					fmt.Printf("%s is a shell builtin\n", commands[1])
				} else {
					fmt.Printf("%s: not found\n", commands[1])
				}
			default:
				fmt.Printf("%s: command not found\n", strings.Join(commands, " "))
			}

		}
	}
}
