package main

import(
	"fmt"
)

func main(){
	// map[KeyType]valueType
	ages := map[string]int{
		"x" : 25,
		"y" :24,
	}
	fmt.Println(ages["x"])

	// make(map[k]v)

	var scores map[string]int   // nil map

	fmt.Println(scores, scores["a"])

	scores = make(map[string]int)

	scores["math"] = 70

	fmt.Println(scores,scores["math"])

	users := map[string]string{
		"u1" : "x",
		"u2" : "y",
		"u3" : "z",
	}
	fmt.Println(users)
	delete(users,"u1")
	fmt.Println(users)
}