package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	fmt.Println("Enter a number : ")
	var input float64
	fmt.Scanf("%f", &input)

	output := input * 4
	fmt.Println(output)

	x := 5
	x += 1
	fmt.Println(x)

	var myString string = "hello" + " " + "world"
	fmt.Println(myString)

	fmt.Println(utf8.RuneCountInString("educational"))

}
