package main

import(
	"fmt"
)

func main(){
	// slice is a common collection type
	// dynamic and can grow

	results :=[]string{"moahmed","thowfiq"}
	fmt.Println(results)

	var num[]int
	num = append(num, 10)
	num = append(num, 20,30)
	fmt.Println(num)
}