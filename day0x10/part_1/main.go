package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
)



type Corrds struct{
	x int
	y int
	depth int
}

var x [4]int = [4]int{1,-1,0,0};
var y [4]int = [4]int{0,-0,1,-1};

func Solve() {

	lake := [][]byte{}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		lake = append(lake, []byte(line))
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	que := [][]Corrds{}
	curQue := []Corrds{}
	for i:= 0; i < len(lake); i++{
		if len(lake[i]) == 0{
			que = append(que, curQue)
			curQue = []Corrds{}
		}
		for j := 0; j < len(lake[i]); j++{
			if '@' == lake[i][j]{
				curQue = append(curQue, Corrds{x: i, y: j})
			}
		}
	}
	que = append(que, curQue)

	ans := 1
	for j := 0; j < len(que); j++ {
		curAns := 0
		for k := 0; k < len(que[j]); k++ {
			vis := map[[2]int]struct{}{}
			dep := map[Corrds]int{}
			bQue := []Corrds{que[j][k]}
			outer:
			for len(bQue) > 0{
				cur := bQue[0]
				bQue = bQue[1:]
				vis[[2]int{cur.x, cur.y}] = struct{}{}
				for i := 0 ; i < 4; i++{
					if cur.x + x[i] >= 0 && cur.x + x[i] < len(lake) &&
					cur.y + y[i] >= 0 && cur.y + y[i] < len(lake[cur.x + x[i]]) &&
					(lake[cur.x + x[i]][cur.y + y[i]] == '.' || lake[cur.x + x[i]][cur.y + y[i]] == 'S'){
					ch := cur
					ch.x = ch.x + x[i]
					ch.y = ch.y + y[i]
					position := [2]int{ch.x, ch.y}
					_, exists := vis[position]
					if exists{
						continue
					}
					vis[position] = struct{}{}
					dep[ch] = cur.depth + 1
					if lake[cur.x + x[i]][cur.y + y[i]] == 'S'{
						curAns += dep[ch]
						lake[cur.x + x[i]][cur.y + y[i]] = '@'
						break outer
					}
					bQue = append(bQue, Corrds{x: ch.x, y: ch.y, depth: dep[ch]})
					}
				}
			}
		}
		ans *= curAns
	}

	fmt.Println(ans)
}


/*

#
.
|
-

F
7
L
J
*/
