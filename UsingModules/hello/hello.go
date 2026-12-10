package main

import (
	"fmt"

	"github.com/mateim41/go_tutorial/tree/master/UsingModules/greetings"
)

func main() {
	message := greetings.Hello("Matei")
	fmt.Println(message)
}
