package main

import "fmt"

func main() {
	fmt.Println("Pointers")

	//create a pointer
	var ptr *int
	fmt.Println(ptr)

	//refering existing variable
	number := 25
	var point = &number
	fmt.Println("pointer ", point)
	fmt.Println("Pointer * ", *point)

	//update pointer value
	*point = *point + 2
	fmt.Println("update Pointer value ", number)

}
