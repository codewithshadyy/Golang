

package main
import "fmt"


func namesList(){
	var names  = [...]string{"kipkoech", "lydia", "shadrack", "wanjiru"}

	var namesLength = len(names)-1

	for i := 0; i<= namesLength; i++{
		fmt.Println(names[i])
	}
}

// parameters and arguments

func describeMe(name string, age int){
	fmt.Println("I am ", name,  age, "years of age ")
}


func main(){
	namesList()
	describeMe("shadrack", 45)
}