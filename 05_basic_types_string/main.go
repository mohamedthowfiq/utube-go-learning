package main

import (
	"fmt"
	"strings"
)

func main(){
	firstName := "Mohamed"
	lastName := "Thowfiq"
	fullName := firstName+" "+lastName
	fmt.Println(fullName)

	fmt.Println(strings.ToUpper(fullName))
}