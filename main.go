package main

import (
	"fmt"
	"kunal/understandingPackages/student"

	"github.com/google/uuid"
)

func main()  {

	id := uuid.New()
	fmt.Println("Generated id:", id)
	student.DisplayStudent()
}