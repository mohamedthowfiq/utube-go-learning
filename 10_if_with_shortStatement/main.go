package main
import(
	"fmt"
)
func main(){
	items:=3
	priceperitem := 30

	if total := items * priceperitem; total >100{
		fmt.Println("elibile for shipping")
	} else{
		fmt.Println("Not elibile for shipping")
	}
}