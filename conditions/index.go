package main
import "fmt"


func main(){


	var a = 4
	var b = 4
	if a > b {
		fmt.Println("A bigger than b")
	} else if b > a {
		fmt.Println("b is bigger than a")
	}else{
		fmt.Println("a and b are equal")
	}
}
