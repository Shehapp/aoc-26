package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Solve() {

	str := ""
	var start int
	var length int
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		if 1 == lineNum {
			str = strings.Fields(line)[1]
		} else if 2 == lineNum {
			start, _ = strconv.Atoi(strings.Fields(line)[2])
		} else if 3 == lineNum {
			length, _ = strconv.Atoi(strings.Fields(line)[2])
		} else {
			panic("wrong line number!!!")
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	idx := 0
	for len(str) < (start + length) {
		runes := []rune(str[idx : 2*idx+1])
		slices.Reverse(runes)

		str = str + string(runes)
		idx++
	}

	fmt.Println(str[start-1 : start+length-1])
}
