package main

import (
	"fmt"
)

// struct group related fields into one type
type user struct{
	id int
	name string
	age int
	email string
}

func main(){

	u1 := user{
		id : 01,
		name : "Thowfiq",
		age: 25,
		email:  "thowfiq0001@gmail.com",
	}

	fmt.Println(u1)
	// mutable by default
	u1.age = 26
	fmt.Println(u1)

	u2 := user{
		name : "john",
		email: "thowfiq0002@gmail.com",
	}

	fmt.Println("partial user:", u2)
}