package main

import (
	"fmt"
	// "kunal/understandingPackages/student"

	// "github.com/google/uuid"
)

func main()  {

	// id := uuid.New()
	// fmt.Println("Generated id:", id)
	// student.DisplayStudent()

// 	var age, marks int = 19,95;
// 	fmt.Println("My age is:", age ,"My marks are:", marks)

	// var(
	// 	name string = "Kunal Kashyap"
	// 	age int = 19
	// 	sgpa float32 = 8.6
	// )
	// fmt.Println("My name is:", name, " ", "My sgpa in 3rd sem is:" ,sgpa ," ", "while I am just",age)


	age := 19
	name := "Kunal"

	age = 20

	fmt.Println(age, name)


	//A constant is a value that cannot be changed after declaration.
	const sem = 4
	// sem = 5 // ERROR

	// fmt.Print(sem) 

	//Zero value
	var resource int

	
	fmt.Println(resource)
	resource++
	fmt.Println(resource)


	//Type inference
	fmt.Printf("%T\n",age)
	fmt.Printf("%T\n",name)
	fmt.Printf("%T\n",resource)

	//go type inference happens at compile time, not runtime.

	//Type conversion 
	// var a int = 10
	// var b float64 = 5.8
	

	//Operators
	c:=10
	d:=5

	fmt.Println("Operators")
	fmt.Println(c+d)
	fmt.Println(d-c)
	fmt.Println(c*d)
	fmt.Println(c/d)
	fmt.Println(c!=d)
	fmt.Println(d == c)
	fmt.Println(d > c)
	fmt.Println(c < d)

	




	
}