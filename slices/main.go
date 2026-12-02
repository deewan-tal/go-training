package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Slices.....")

	var fruits = []string{"apple", "banana", "orange"}
	fmt.Println("fruits ", fruits)
	fmt.Printf("fruits types %T\n", fruits)

	//append values
	fruits = append(fruits, "mango", "peach")
	fmt.Println("fruits ", fruits)

	//slices array
	fruits = append(fruits[1:3])
	fmt.Println("fruits ", fruits)

	// use make

	scores := make([]int, 4)
	scores[0] = 245
	scores[1] = 356
	scores[2] = 863
	scores[3] = 990

	fmt.Println(scores)

	// append mores
	scores = append(scores, 362, 783, 698)
	fmt.Println(scores)

	sort.Ints(scores)
	fmt.Println(scores)

	// remove a value

	var places = []string{"delhi", "mumbai", "jaipur", "chennai", "goa"}
	fmt.Println(places)
	index := 2
	places = append(places[:index], places[index+1:]...)
	fmt.Println(places)
}
