package main

import "fmt"

func main() {
	var name string
	var age int

	fmt.Print("Hello, what is your name? ")
	fmt.Scanln(&name)

	if name == "" {
		name = "stranger"
	}
	fmt.Println("your name is: " + name + "!")

	fmt.Print("How old are you? ")
	_, err := fmt.Scanln(&age)

	if err != nil {
		fmt.Println("sorry, i need a number")
		return
	}

	if age < 0 {
		fmt.Println("negative age? really?")
		return
	}
	if age > 150 {
		fmt.Println("wow, you are immortal!")
	}

	fmt.Println("your age is:", age, "!")
	fmt.Println("nice to meet you,", name, "you are", age, "years old")
}
