package main

import (
	"fmt"
	
)

func main()  {
	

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