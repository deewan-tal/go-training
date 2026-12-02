package main

import "fmt"

func main() {
	fmt.Println("Maps....")

	language := make(map[string]string)

	language["js"] = "javascript"
	language["rb"] = "ruby"
	language["py"] = "python"
	language["go"] = "goland"

	fmt.Println("language maps, ", language)

	//delete a value in map
	delete(language, "rb")

	fmt.Println("language maps, ", language)

	//iterate over map
	for key, value := range language {
		fmt.Printf("Key %v, Value is %v\n", key, value)
	}

}
