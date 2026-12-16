package main

import "fmt"

func main(){


	// using []datatype{}format to create a slice
	var languages = []string{"js", "python", "Go", "java"}

	fmt.Println(cap(languages), len(languages))


	// creating slice from an array

	var numbers = [...]int{1, 45, 67, 89, 100, 56}
	slicedNumbers :=numbers[3:5]

	fmt.Println(slicedNumbers)

	// creating slice with a make() function

	var schools = make([]string, 5, 10)
	schools = append(schools, "uon", "jkuat", "mku", "uoe")
	fmt.Println(schools)

}