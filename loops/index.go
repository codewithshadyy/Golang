

package main
import "fmt"


func main(){


	var names = [...]string{"kipkoech", "james", "shadrack", "kimathi", "leila"}

	// the for loop

	for i := 0; i<= len(names)-1; i++{

		fmt.Println(names[i])
	}
}

