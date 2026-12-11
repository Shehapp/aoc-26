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
			for k := i; k < col; k++{
				for l := j + 1; l < row; l++{
					if '#' == mp[l][k] && (j-(k-i) >= 0 && i+(l-j) < col) && '#' == mp[j-(k-i)][i+(l-j)] && (l-(k-i) >= 0 && k+(l-j) < col) && '#' == mp[l-(k-i)][k+(l-j)]{
						ans++
					}
				}
			}
		}
	}

	fmt.Println(ans)
}
