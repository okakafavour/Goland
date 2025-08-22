package main

import "fmt"

func main() {
	printMe()

	var numerator int = 14
	var denominator int = 2
	var result, remainder int = intDivision(numerator, denominator)
	fmt.Printf("The result of the integer division is %v with remainder %v", result, remainder)

	var firstNumber int = 4
	var secondNumber int = 5

	var myResult int = addNumbers(firstNumber, secondNumber)
	fmt.Println(myResult)

}

func printMe() {
	fmt.Println("Eric is a naught boy")
}

func intDivision(numerator int, denominator int) (int, int) {
	var myResult = numerator / denominator
	var remainder = numerator % denominator
	return myResult, remainder
}

func addNumbers(firstNumber int, secondNumber int) int {
	var result = firstNumber + secondNumber
	return result
}
