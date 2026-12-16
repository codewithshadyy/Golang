
package main

import "fmt"



func main(){
	var names  = [4]string{"shadie", "shadarck", "kipkoech"}
	var numbers = [...]int{1, 2, 3, 6,7}
	names[1] = "kipson"

	fmt.Println(names, len(names))
	fmt.Println(numbers)
}