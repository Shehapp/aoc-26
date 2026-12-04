package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
)


func Solve() {

	ans := 0
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		outer:
		for i := 0; i < len(line); i++{
			sz := i + 1
			sub := []rune(line[0:sz])
			for j := 0; j < len(line); j++{
				if sub[j%sz] == rune(line[j]) || '?' == line[j]{
					continue
				}else if '?' == sub[j%sz]{
					sub[j%sz] = rune(line[j])
				}else if sub[j%sz] != rune(line[j]){
					continue outer
				}
			}
			ans += sz
			break
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(ans)
}