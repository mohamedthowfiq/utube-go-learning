package main 

import(
	"fmt"
)

func main(){
	points := map[string]int{
		"a" : 10,
		"b" : 0,
	}
	fmt.Println("a",points["a"])
	fmt.Println("b",points["b"])
	fmt.Println("c",points["c"])

	valb,okb:=points["b"]
	_,okc:=points["c"]
	
	fmt.Println(valb,okb)
	fmt.Println(okc)

	if _,ok:=points["c"];ok{
		fmt.Println("Allowed")
	}else{
		fmt.Println("not allowed")
	}

	prices := map[string]int{
		"x" : 500,
		"y" : 1000,
	}
	total :=0
	for item,price := range prices{
		fmt.Println("first",item,price)
		total = total + price
	}
	fmt.Println(total)

	for _,price:= range prices{
		total = total + price
	}
	fmt.Println(total)

}