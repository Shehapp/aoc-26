package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
)


func Solve() {

	str := ""
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		str = str + line
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ans := 0
	outer:
	for i := 0; i < len(str); i++{
		sz := i + 1
		sub := []rune(str[0:sz])
		for j := 0; j < len(str); j++{
			if sub[j%sz] == rune(str[j]) || '?' == str[j]{
				continue
			}else if '?' == sub[j%sz]{
				sub[j%sz] = rune(str[j])
			}else if sub[j%sz] != rune(str[j]){
				continue outer
			}
		}
		ans += sz
		break
	}

	fmt.Println(ans)
}