package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strconv"
)

func Solve() {
	freq := map[int]int{10000000: 10000000}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		v, err := strconv.Atoi(line)
		if err != nil {
			return fmt.Errorf("line %d: %w", lineNum, err)
		}
		freq[v]++
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	top := [3]int{10000000, 10000000, 10000000}
	for k, v := range freq {
		if v <= freq[top[0]] {
			top[2] = top[1]
			top[1] = top[0]
			top[0] = k
		} else if v <= freq[top[1]] {
			top[2] = top[1]
			top[1] = k
		} else if v <= freq[top[2]] {
			top[2] = k
		}
	}
	fmt.Println(top[0] * top[1] * top[2])
}
