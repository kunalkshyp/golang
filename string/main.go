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
	
}