package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	logic()
}

func logic() {
	menu()

	fmt.Print("How many guests do you have: ")
	var numOfGuest int
	fmt.Scanln(&numOfGuest)

	fmt.Print("What pizza type do you want to buy: ")
	reader := bufio.NewReader(os.Stdin)
	pizzaType, _ := reader.ReadString('\n')
	pizzaType = strings.ToLower(strings.TrimSpace(pizzaType))

	if pizzaType == "odogwu" {
		result := 12 - numOfGuest
		fmt.Printf("The slice of pizza remains: %d\n", result)

	} else if pizzaType == "big boys" {
		result := 8 - numOfGuest
		fmt.Printf("The slice of pizza remains: %d\n", result)

	} else if pizzaType == "sapa size" {
		result := 4 - numOfGuest
		fmt.Printf("The slice of pizza remains: %d\n", result)

	} else if pizzaType == "small money" {
		result := 6 - numOfGuest
		fmt.Printf("The slice of pizza remains: %d\n", result)
	} else {
		fmt.Println("Invalid pizza type entered.")
	}
}

func menu() {
	fmt.Print(`
   ================================================
   PizzaType     Number Of Slices    Price per box
   ================================================
	Sapa size           4                2,500 
	
	Small Money         6                2,900

	Big Boys            8                4,000

	Odogwu              12               5,200
   ================================================
`)
}
