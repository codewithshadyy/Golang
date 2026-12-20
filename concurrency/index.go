

package main

import (
	"fmt"
	"time"
)

func display(str string){
	for i := 1; i <= 3; i++{

		fmt.Println(str)

	}
}

func main(){
	go display("codewithshadyy")

     time.Sleep(time.Second)
	display("See me niggah!!")
}