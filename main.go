package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	bank "github.com/tamer575/assignment1/bank"
	"github.com/tamer575/assignment1/library"
	shape "github.com/tamer575/assignment1/shapes"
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
		case "2":
			shape.Run(sc)
		case "3":
		case "4":
			bank.Run()
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
