package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Time Package")

	presentTime := time.Now()
	fmt.Println(presentTime)

	formatted := presentTime.Format("02-01-2006 15:04:05 Monday")
	fmt.Println(formatted)

	createdDate := time.Date(2026, time.December, 1, 12, 12, 12, 12, time.UTC)
	fmt.Println(createdDate)
	fmt.Println(createdDate.Format("02-01-2006 15:04:05 Monday"))

}
