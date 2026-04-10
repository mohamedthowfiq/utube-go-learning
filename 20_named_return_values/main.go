package main

import "fmt"

func divide(a int,b int)(divide int,sum int){
	divide = a / b
	sum = a + b
	return
}

func main(){
	fmt.Println(divide(10,2))
}