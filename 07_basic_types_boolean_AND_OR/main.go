package main

import(
	"fmt"
)

func main(){
	isLogged := true
	isAdmin := false
	hasSubscription := true

	canOpenDasboard := isLogged && hasSubscription

	canDeletePost := isAdmin || (isLogged && hasSubscription)

	fmt.Println(canOpenDasboard,canDeletePost)

	age := 25

	isAdult := age > 18

	fmt.Println(isAdult)

	
}