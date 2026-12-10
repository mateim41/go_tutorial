package greetings

import (
	"fmt"
)

// in Go a function whose name starts with a capital letter can be called
// by a function not in the same package

func Hello(name string) string {
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	// := declares and initializes in a single line
	return message
}
