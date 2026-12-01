package main

import "fmt"

const token string = "iaubdowu9wnsoa92noa"

func main() {
	fmt.Println("Variable")
	var username string = "deewan"
	fmt.Println(username)

	fmt.Println("Variable Types")
	fmt.Printf("variable type is %T \n", username)

	var isBoolean bool = false
	fmt.Printf("variable type is %T \n", isBoolean)

	var value uint8 = 255
	fmt.Printf("variable type is %T \n", value)

	var largeValue uint16 = 1000
	fmt.Printf("variable type is %T \n", largeValue)

	var float float32 = 255.7294920285902
	fmt.Printf("variable type is %T \n", float)

	var largeFloat float64 = 255.7294920285902
	fmt.Printf("variable type is %T \n", largeFloat)

	var somevalue int
	fmt.Println(somevalue)
	fmt.Printf("variable type is %T \n", somevalue)

	numberOfUsers := 300000
	fmt.Println(numberOfUsers)
	fmt.Printf("variable type is %T \n", numberOfUsers)

	fmt.Println(token)
	fmt.Printf("variable type is %T \n", token)
}
