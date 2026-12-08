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
	var start uint64
	var length int
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		if 1 == lineNum {
			str = strings.Fields(line)[1]
		} else if 2 == lineNum {
			tmpp, _ := strconv.Atoi(strings.Fields(line)[2])
			start = uint64(tmpp)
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

	const G uint64 = 100000000000000
	const A uint64 = 14142135 //a^2 + a >= 100000000000000

	b := uint64(A) * uint64(A+1) / uint64(2)
	b += uint64(len(str))
	diff := uint64(G) - uint64(b)
	diff += uint64(start) + 1

	steps := 0
	for uint64(len(str)) < 2*A {
		runes := []rune(str[steps : 2*steps+1])
		steps++
		slices.Reverse(runes)
		str = str + string(runes)
	}

	runes := []rune(str[(A + 1) : 2*(A+1)+1])
	slices.Reverse(runes)
	str = string(runes)
	fmt.Println(str[diff:diff+uint64(length)])
}
