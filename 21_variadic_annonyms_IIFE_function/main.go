package main

import "fmt"

func sumAll(a ...int)int{
  total :=0
  for _,currentVal := range a{
	total = total + currentVal
  }
  return total

}

func main(){
	fmt.Println(sumAll(1,2,3,4,5))

	values := []int{10,20,30}
	fmt.Println(sumAll(values...))
    
	// Annonyms function
	res :=func(n int)int{
		return n * n
	}
	fmt.Println(res(2))

	// IIFE function  (Immediately Invoked Function Expression)
	res1:=func(x int,y int)int{
		return x + y
	}(1,2)
	fmt.Println(res1)

}