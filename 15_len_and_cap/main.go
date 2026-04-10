package main

import "fmt"

func main(){
	
	// make([]type,len,cap)
	score:=make([]int,0,5)
	fmt.Println(score,len(score),cap(score))

	score = append(score, 100)
	fmt.Println("after appending 100 : ",score,len(score),cap(score))

	score = append(score, 200,300)
	fmt.Println("after appending 200 and 300 : ",score,len(score),cap(score))

	score = append(score, 400,500)
	fmt.Println("after appending 400 and 500 : ",score,len(score),cap(score))
    // if in case we are  exceeding capcity, go grows the backing array (usually doubles)
	score = append(score, 600)
	fmt.Println("after appending 600",score,len(score),cap(score))
	
	todo :=[]string{"do youtube","workout"}

	more :=[]string{"running"}

	todo = append(todo, more...)

	fmt.Println(todo)
}