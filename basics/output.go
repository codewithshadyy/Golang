

// outputs


package main
import "fmt"

var name, age = "kipkoech", 21

func main(){


	fmt.Print("-----using print() function-----\n")
	fmt.Print(name," ", age, "\n")


	fmt.Println("----using Println function------")
	fmt.Println(name, age)



	fmt.Printf("-----using Printf() function-------\n")

	fmt.Printf("My name is %v and I am %v\n", name, age)
	fmt.Printf("My name type is %T and my age type is %T\n", name, age)
}