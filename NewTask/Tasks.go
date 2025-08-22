package main

import "fmt"

func main() {
	convertingSquareMeterIntoPing()
	convertingPoundsIntoKilogram()
	convertFeetIntoMeter()
}

func convertingSquareMeterIntoPing() {
	fmt.Print("Enter number in square meter: ")
	var number int
	fmt.Scanf("%d/n", &number)

	var result = float32(number) * float32(0.3025)
	fmt.Print(result)
}

func convertingPoundsIntoKilogram() {
	fmt.Print("Enter a number in pounds: ")
	var number int
	fmt.Scanf("%d/n", &number)

	var result = float32(number) * float32(0.454)
	fmt.Print(result)
}

func convertFeetIntoMeter() {
	fmt.Print("Enter a value for feet: ")
	var value int
	fmt.Scanf("%d/n", &value)

	var result = float32(0.305) * float32(value)
	fmt.Print(result)
}
