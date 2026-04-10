package main

import "fmt"


func add(a int,b int)int{
	return a + b
}

func sumandproduct(a int,b int) (int,int){
	sum := a + b
	product := a * b
	return  sum,product
}
func main(){
	fmt.Println(add(2,3))
	fmt.Print(sumandproduct(2,2))
}