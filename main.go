package main

import (
	"fmt"

	go_say_hello "github.com/bayuf/Go-Say-Hello/v2"
)

func main() {
	say := go_say_hello.SayHello("Bayu")

	fmt.Println(say)
}
