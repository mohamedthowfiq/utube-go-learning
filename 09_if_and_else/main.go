package main
import(
	"fmt"
)

func main(){
	score := 72

	if score > 90{
		fmt.Println("A grade")
	} else if 75 < score && score <=90{
		fmt.Println("B grade")
	} else if 60 < score && score <=75{
		fmt.Println("C grade")
	}else{
		fmt.Println("D grade")
	}
}