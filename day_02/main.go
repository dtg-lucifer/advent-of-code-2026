package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	colors := "roygbv"
	order := "rvbgyo"

	data, _ := os.ReadFile("input.txt")

	program := strings.TrimSpace(string(data))

	current := 0
	total_distance := 0

	counts := make(map[rune]int)

	for _, ins := range program {
		counts[ins]++
	}

	for _, ins := range order {
		target := strings.IndexRune(colors, ins)
		count := counts[ins]

		for i := 0; i < count; i++ {
			distance := (target - current + 6) % 6
			if distance == 0 {
				distance = 6
			}

			total_distance += distance
			current = target
		}
	}

	fmt.Println(total_distance)
}
