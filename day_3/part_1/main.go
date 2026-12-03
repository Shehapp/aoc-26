package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
)


func Solve() {

	mp := []string{} 
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		mp = append(mp, line)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	row, col := len(mp), len(mp[0])
	ans := 0

	for i := 0 ; i < col; i++{
		for j := 0; j < row; j++{
			if '#' != mp[j][i]{
				continue
			}
			for h := j + 1; h < row; h++{
				if '#' != mp[h][i]{
					continue
				}
				if i+(h-j) < col && '#' == mp[j][i+(h-j)] && '#' == mp[h][i+(h-j)]{
					ans++
				}
			}
		}
	}
	
	fmt.Println(ans)
}