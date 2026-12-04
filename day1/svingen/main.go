package main

import (
	"advent-of-code/fundamentals/input"
	"advent-of-code/fundamentals/terminal"
	"advent-of-code/solution/part_1"
	"advent-of-code/solution/part_2"
)

func main() {
	var name string = "Advent of Code"
	var year int = 2026
	var day int = 1
	var inputFilePath = "./input.txt"

	var data []string
	var inputErr error
	data, inputErr = input.ReadLines(inputFilePath)
	if inputErr != nil {
		terminal.PrintError(inputErr.Error())
	}

	terminal.PrintTitle(name, year, day)

	part, err := terminal.ChoosePart()
	if err != nil {
		terminal.PrintError(err.Error())
		return
	}

	if part == 1 {
		part_1.Execute(data)
	} else if part == 2 {
		part_2.Execute(data)
	} else {
		terminal.PrintError("NO SUCH PART")
	}
}
