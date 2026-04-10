package main

import (
	"fmt"
	"log"
	"strconv"
)

func main(){

	// go don't use exceptions for normal failures
	// functions --> return errors as normal return values

	/*
		val,err := something()
		if err != nil  (handle the error) 
	*/
	if err:= run();err !=nil{
		log.Fatal(err)
	}
}

func run() error{
	input := "3"
	level,err := parselevel(input)
	if err != nil{
		return err
	}

	fmt.Println("Selected level ",level)
	return nil
}

func parselevel(s string)(int,error){
	// (value,err)
	// nil error --> success
	// not nil --> failure

	// pattern
	n,err := strconv.Atoi(s)
	if err !=nil{
		return 0,fmt.Errorf("level must be a number")
	}
	if n < 1 || n > 5{
		return 0,fmt.Errorf("level must be 1 to 5")
	}
	return n,nil 
}
 