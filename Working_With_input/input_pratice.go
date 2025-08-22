package main

import "fmt"

func main() {
	userInput()
	addingThreeInput()
	dividingTwoNumbers()
}

func userInput() {
	fmt.Println("Enter first number: ")
	var firstInput int
	fmt.Scanf("%d\n", &firstInput)

	fmt.Println("Enter second number")
	var secondNumber int
	fmt.Scanf("%d\n", &secondNumber)

	var result = firstInput + secondNumber
	fmt.Println("Result :", result)
}

func addingThreeInput() {
	fmt.Println("Enter first integer: ")
	var firstInteger int
	fmt.Scanf("%d\n", &firstInteger)

	fmt.Println("Enter second integer: ")
	var secondInteger int
	fmt.Scanf("%d\n", &secondInteger)

	fmt.Println("Enter third integer: ")
	var thirdInteger int
	fmt.Scanf("%d\n", &thirdInteger)

	var result = (firstInteger + secondInteger) - thirdInteger
	fmt.Println("Result: ", result)
}

func dividingTwoNumbers() {
	fmt.Print("Enter the first number: ")
	var firstNumber int
	fmt.Scanf("%d\n", &firstNumber)

	fmt.Print("Enter second number: ")
	var secondNumber int
	fmt.Scanf("%d\n", &secondNumber)

	var result = firstNumber / secondNumber
	fmt.Println("Result: ", result)

}
