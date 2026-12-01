package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func Solve() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	freq := map[int]int{10000000: 10000000}
	for scanner.Scan() {
		v, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		freq[v]++
	}
	if err := scanner.Err(); err != nil {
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
