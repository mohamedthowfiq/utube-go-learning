package main

import(
	"fmt"
)

type User struct{
	name string
	age int
}


func main(){

	u:=User{
		name:"Thowfiq",
		age: 25,
	}
	fmt.Println("before : ",u.age)
	u.Birthday()
	fmt.Println("after :",u.age)
}

func (u *User) Birthday(){

	u.age++
}