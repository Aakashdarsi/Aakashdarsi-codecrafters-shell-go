package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	for {
		fmt.Print("$ ")
		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			log.Fatal(err)
		} else {
			var commands = command[:len(command)-1]
			fmt.Printf("%s: command not found\n", commands)
		}
	}

}
