package main

import "fmt"

func main() {
	fmt.Println("If else....")

	loginCount := 10
	var result string

	if loginCount < 10 {
		result = "Regular User"
	} else if loginCount > 10 {
		result = "watch out"
	} else {
		result = "exactly 10 login count"
	}

	fmt.Println(result)

	// initialize in if condition

	if num := 3; num < 10 {
		fmt.Println("num is less than 10")
	} else {
		fmt.Println("num is greater than 10")
	}
}
