package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tamer575/assignment1/library"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !sc.Scan() {
			return
		}
		switch strings.TrimSpace(sc.Text()) {
		case "1":
			library.Run(sc)
		case "2", "3", "4":
			fmt.Println("Not implemented yet")
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
