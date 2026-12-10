package main

import (
	"fmt"

	"example.com/greetings"
)

func main() {
	message := greetings.Hello("Matei")
	fmt.Println(message)
}
