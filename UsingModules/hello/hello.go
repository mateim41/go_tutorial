package main

import (
	"fmt"

	"github.com/mateim41/go_tutorial/UsingModules/greetings"
)

func main() {
	message := greetings.Hello("Matei Mihailov")
	fmt.Println(message)
}
