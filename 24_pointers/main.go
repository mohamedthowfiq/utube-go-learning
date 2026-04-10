package main

import (
	"fmt"
)

func main(){
	// pointers stores the memory address of any value

	// &x -> address of x (makes a pointer)
	// *p -> dereference (go to that address and read\write)

	x:=10
	fmt.Println("before call",x)
	addition(&x)
	fmt.Println("after call",x)

}



func addition(x *int){
	*x = *x + 5
}