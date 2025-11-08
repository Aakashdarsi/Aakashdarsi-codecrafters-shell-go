package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatal(err)
		} else {
			var commands = strings.Split(command[:len(command)-1], " ")

			if commands[0] == "exit" {
				var statusCode = commands[1]
				switch statusCode {
				case "0":
					os.Exit(0)
				case "1":
					os.Exit(1)
				default:

				}
			} else if commands[0] == "echo" {
				fmt.Println(strings.Join(commands[1:], " "))
			} else {
				fmt.Printf("%s: command not found\n", commands[0])
			}
		}
	}

}
