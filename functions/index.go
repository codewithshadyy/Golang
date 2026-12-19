

package main
import "fmt"


func namesList(){
	var names  = [...]string{"kipkoech", "lydia", "shadrack", "wanjiru"}

	var namesLength = len(names)-1

	for i := 0; i<= namesLength; i++{
		fmt.Println(names[i])
	}
}


func main(){
	namesList()
}