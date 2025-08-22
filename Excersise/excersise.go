package main

import "fmt"

func main() {
	//readingAndAdditionNumbersFromUser()
	array()
	//slice()
	//mapExercise()
	//loops()
}

func readingAndAdditionNumbersFromUser() {
	fmt.Print("Enter the first number: ")
	var firstNumber int
	fmt.Scanf("%d\n", &firstNumber)

	fmt.Print("Enter the second Number: ")
	var secondNumber int
	fmt.Scanf("%d\n", &secondNumber)

	var result = firstNumber + secondNumber
	fmt.Println(result)
}

func array() {
	intArr := [...]int32{1, 2, 3, 4, 5, 6, 7}
	fmt.Println(intArr)

	var intSlice = []int32{4, 5, 6}
	intSlice = append(intSlice, 7)
	fmt.Println(intSlice)
}

func slice() {

	var intSlice []int32 = []int32{4, 5, 6, 7}
	intSlice = append(intSlice, 8)

	var intSlice2 []int32 = []int32{8, 9}
	intSlice2 = append(intSlice, intSlice2...)
	fmt.Println(intSlice2)

}

func mapExercise() {
	var myMap map[string]uint8 = make(map[string]uint8)
	fmt.Println(myMap)

	var myMap2 = map[string]uint8{"james": 23, "ope": 20}
	fmt.Println(myMap2["james"])
	fmt.Println(myMap2["ope"])
	var age, ok = myMap2["james"]
	delete(myMap2, "ope")
	if ok {
		fmt.Printf("The age is %v\n", age)
	} else {
		fmt.Println("Invalid name")
	}

	for name := range myMap2 {
		fmt.Printf("Name: %v\n", name)
	}
}

func loops() {
	for count := 1; count < 10; count += 2 {
		fmt.Print(count)
	}

	intArr := [4]int32{1, 2, 3, 4}
	for count := 0; count < len(intArr); count++ {
		fmt.Print(count)
	}
}
