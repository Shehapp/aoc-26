package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strings"
)

const col = "roygbv"
const sz = len(col)
var nor = map[rune]rune{'r':0, 'o':1, 'y':2, 'g':3, 'b':4, 'v':5}


func rec(cur rune, freq map[rune]int, str *string){
	if len(freq) == 0{
		return
	}

	for i:= 0; i < sz; i++{
		idx := (sz + int(cur)) - i
		idx = idx % sz
		v, exist := freq[rune(idx)]
		if(exist){
			*str = *str + strings.Repeat(string(col[idx]), v)
			delete(freq, rune(idx))
			rec(rune(idx), freq, str)
			return
		}
	}
}


func rearrange(line string) (str string){
	freq := map[rune]int{}
	for _,v := range line{
		freq[nor[v]]++
	}
	rec('r', freq, &str)
	return
}

func Solve() {

	nor := map[rune]byte{'r':0, 'o':1, 'y':2, 'g':3, 'b':4, 'v':5}
	mat := [sz][sz]int{}
	for i,v := range col{
		for ii,vv := range col{
			if i < ii{
				mat[nor[v]][nor[vv]] = ii - i
			}else if(i == ii){
				mat[nor[v]][nor[vv]] = sz
			}else{
				mat[nor[v]][nor[vv]] = (sz - i) + ii
			}
		}
	}
	ans := 0
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		line = "r" + rearrange(line)
		fmt.Println(line)
		for i := 1; i < len(line); i++{
			ans += mat[nor[rune(line[i-1])]][nor[rune(line[i])]]
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(ans)
}