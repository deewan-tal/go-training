package main

import "fmt"

func main() {
	fmt.Println("structs....")
	// no inheritance or super or parent

	student := User{"deewan", "deewan@exsmple.com", true, 22}
	fmt.Println(student)
	fmt.Printf("student details: %+v\n", student)
	fmt.Printf("Name is %v and email is %v ", student.Name, student.Email)

}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}
