package main

import (
	"fmt"
	// "strings"
)

func main()  {

	//Declaring a string
	str:= "Golang"
	fmt.Println(str)


	//Traversing a string
	//Method 1: For loop

	for i := 0; i < len(str); i++ {
		fmt.Printf("%c",i)
		
	}

	//Range method
	for index,char := range str {
		fmt.Println(index,string(char))
	}


	// name := "KUNAL KASHYAP"
	// fmt.Println(strings.ToLower(name))
	// fmt.Println(strings.ContainsAny(name,"A"))
	// fmt.Println(strings.ToTitle(name))

	// s:= "		hello 		go!		"
	// fmt.Println(strings.TrimSpace(s))
	// fmt.Println(strings.Trim(s,"	"))
	// fmt.Println(strings.TrimPrefix("Golang","Go"))
	// fmt.Println(strings.TrimSuffix("Golang", "lang"))
	
}