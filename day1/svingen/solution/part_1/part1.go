package part_1

import (
	"advent-of-code/fundamentals/terminal"
	"strconv"
)

func Execute(input []string) {
	entries := make(map[string]int)

	// Add entires to hash map
	for _, num := range input {
		entries[num]++
	}

	type CommonEntry struct {
		Key   string
		Count int
	}

	mostCommon := [3]CommonEntry{}

	// Find most common entries
	for key, count := range entries {
		for i, entry := range mostCommon {
			if entry.Key == "" || count > entry.Count {
				for j := len(mostCommon) - 1; j > i; j-- {
					mostCommon[j] = mostCommon[j-1]
				}

				mostCommon[i] = CommonEntry{
					Key:   key,
					Count: count,
				}
				break
			}
		}
	}

	// Find result
	result := 1
	for _, entry := range mostCommon {
		number, err := strconv.Atoi(entry.Key)
		if err != nil {
			terminal.PrintError("Something weird about these keys ..?")
			continue
		}
		result *= number
	}

	terminal.PrintSuccess("Answer: " + strconv.Itoa(result))
}
