package main

import (
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type thingy struct {
	key   string
	count int
}

var unknown = thingy{
	key:   "unknown",
	count: 0,
}

var count_maxxing = thingy{
	key:   "maxxx",
	count: 10000,
}

func main() {
	file_input, err := os.ReadFile("./input1")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Lines(string(file_input))
	lines_map := make(map[string]int)
	leaderboard := []thingy{unknown, unknown, unknown, unknown}
	for line_untrimmed := range lines {
		line := strings.TrimSpace(line_untrimmed)
		count := lines_map[line] + 1
		lines_map[line] = count

		already_leader := false
		for index, current := range leaderboard {
			already_leader = current.key == line
			if already_leader {
				current.count = count
				leaderboard[index] = current
				break
			}
		}

		if !already_leader {
			leaderboard[0] = thingy{key: line, count: count}
		}

		slices.SortFunc(leaderboard, func(a, b thingy) int {
			return cmp.Compare(a.count, b.count)
		})

		leaderboard = []thingy{unknown, leaderboard[1], leaderboard[2], leaderboard[3]}
	}
	third := leaderboard[1]
	second := leaderboard[2]
	first := leaderboard[3]
	fmt.Printf("Third place: %s: %d", third.key, third.count)
	fmt.Printf("\nSecond place: %s: %d", second.key, second.count)
	fmt.Printf("\nFirst place: %s: %d", first.key, first.count)
	third_key, _ := strconv.ParseInt(third.key, 10, 0)
	second_key, _ := strconv.ParseInt(second.key, 10, 0)
	first_key, _ := strconv.ParseInt(first.key, 10, 0)
	fmt.Printf("\nNumber: %d", third_key*second_key*first_key)

	// Part 2
	//
	loserboard := make([]thingy, 0, len(lines_map))
	for key, count := range lines_map {
		loserboard = append(loserboard, thingy{key: key, count: count})
	}
	slices.SortFunc(loserboard, func(a, b thingy) int {
		return cmp.Compare(a.count, b.count)
	})
	third = loserboard[0]
	second = loserboard[1]
	first = loserboard[2]
	fmt.Printf("Third place: %s: %d", third.key, third.count)
	fmt.Printf("\nSecond place: %s: %d", second.key, second.count)
	fmt.Printf("\nFirst place: %s: %d", first.key, first.count)
	third_key, _ = strconv.ParseInt(third.key, 10, 0)
	second_key, _ = strconv.ParseInt(second.key, 10, 0)
	first_key, _ = strconv.ParseInt(first.key, 10, 0)
	fmt.Printf("\nNumber: %d", third_key*second_key*first_key)
}
