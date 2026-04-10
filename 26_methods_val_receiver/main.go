package main

import(
	"fmt"
)

type User struct{
	name string
	age int
}


func main(){

	u:= User{
		name:"thowfiq",
		age:25,
	}
	fmt.Println(u.Intro())

}

// val receiver means this method receives a copy  of the User
func (u User) Intro() string{

	return fmt.Sprintf("Hi,I am %s",u.name)
}