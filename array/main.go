package main

import "fmt"

func main() {
	fmt.Println("Array....")

	var myArray [5]string
	myArray[0] = "mon"
	myArray[1] = "tue"
	myArray[2] = "wed"

	fmt.Println("myArray - ", myArray)
	fmt.Println("my Array Length", len(myArray))

	var veglist = [3]string{"potato", "beans", "cabbage"}
	fmt.Println("veg list", veglist)

}
