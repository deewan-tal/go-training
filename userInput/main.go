package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	message := "user input"
	fmt.Println(message)

	// string input
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter input")
	input, _ := reader.ReadString('\n')
	fmt.Println("Input : ", input)
	fmt.Printf("user input type %T", input)
}
