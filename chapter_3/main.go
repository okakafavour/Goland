package main

import "fmt"

func main() {
	fmt.Println("1 + 1 =", 1.0+1.0)
	fmt.Println(len("Hello world"))
	fmt.Println("Hello world"[1])
	fmt.Println("Hello" + "world")

	var myVar = "My last holiday"
	fmt.Println(myVar)

	var floatNum32 float32 = 10.1
	var intNum32 int32 = 2
	var result float32 = floatNum32 + float32(intNum32)
	fmt.Println(result)

	var intNum1 = 2
	var intNum2 = 4
	fmt.Println(intNum1 / intNum2)
	fmt.Println(intNum1 % intNum2)

	const x string = "i dont even understand what is wrong this morning"
	fmt.Println(x)
}
