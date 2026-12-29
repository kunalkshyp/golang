package main

import (
	"fmt"
	
)

func main()  {
	// name := "KUNAL KASHYAP"
	// fmt.Println(strings.ToLower(name))
	// fmt.Println(strings.ContainsAny(name,"A"))
	// fmt.Println(strings.ToTitle(name))

	// s:= "		hello 		go!		"
	// fmt.Println(strings.TrimSpace(s))
	// fmt.Println(strings.Trim(s,"	"))
	// fmt.Println(strings.TrimPrefix("Golang","Go"))
	// fmt.Println(strings.TrimSuffix("Golang", "lang"))

	//For Loop
	for i:=0 ; i < 50 ; i++ {
		fmt.Println(i)
	}

	//While Loop
	n:=10
	for n < 5{
		n*=2
	}

	//Infinite loop
	for {
		fmt.Println("Running...")
	}
	
	

}