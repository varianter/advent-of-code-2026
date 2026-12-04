package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	file_input, err := os.ReadFile("./input1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(string(file_input))
}
