package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type Entry struct {
	ID    int
	Count int
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	var input []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, _ := strconv.Atoi(scanner.Text())
		input = append(input, value)
	}

	fmt.Println(most_occuring(input))
}

func most_occuring(list []int) int64 {
	counters := make(map[int]int)

	for _, value := range list {
		counters[value]++
	}

	var entries []Entry
	for id, count := range counters {
		entries = append(entries, Entry{id, count})
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[j].Count < entries[i].Count
	})

	result := int64(1)

	for _, entry := range entries[:3] {
		result *= int64(entry.ID)
	}

	return result
}
