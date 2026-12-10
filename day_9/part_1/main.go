package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
)

type TILE byte

const (
	Hash       TILE = '#'
	Dot        TILE = '.'
	Vertical   TILE = '|'
	Horizontal TILE = '-'

	F     TILE = 'F'
	Seven TILE = '7'
	L     TILE = 'L'
	J     TILE = 'J'
)

func deduce(mainboard [][]TILE, tile TILE, x, y int) bool {
	switch tile {
	case Vertical:
	if (x-1) >= 0 && (Dot == mainboard[x-1][y] || Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y]) && 
	   (x+1) < len(mainboard) && (Dot == mainboard[x+1][y] || Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y]) &&
	   !((y-1) >= 0 && (Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1])) &&
	   !((y+1) < len(mainboard[0]) && (Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1])){
		return true
	}
	case Horizontal: //-
	if (y-1) >= 0 && (Dot == mainboard[x][y-1] || Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1]) && 
	   (y+1) < len(mainboard[0]) && (Dot == mainboard[x][y+1] || Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1]) &&
	   !((x-1) >= 0 && (Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y])) &&
	   !((x+1) < len(mainboard) && (Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y])){
		return true
	}
	case F:
	if (y+1) < len(mainboard[0]) && (Dot == mainboard[x][y+1] || Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1])  && 
	   (x+1) < len(mainboard) && (Dot == mainboard[x+1][y] || Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y]) &&
	   !((x-1) >= 0 && (Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y])) &&
	   !((y-1) >= 0 && (Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1])){
		return true
	}
	case Seven:
	if (y-1) >= 0 && (Dot == mainboard[x][y-1] || Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1])  && 
	   (x+1) < len(mainboard) && (Dot == mainboard[x+1][y] || Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y]) &&
	   !((x-1) >= 0 && (Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y])) &&
	   !((y+1) < len(mainboard[0]) && (Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1])){
		return true
	}
	case L:
	if (x-1) >= 0 && (Dot == mainboard[x-1][y] || Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y])  && 
	   (y+1) < len(mainboard[0]) && (Dot == mainboard[x][y+1] || Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1]) &&
	   !((y-1) >= 0 && (Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1])) && 
	   !((x+1) < len(mainboard) && (Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y])){
		return true
	}
	case J:
	if (y-1) >= 0 && (Dot == mainboard[x][y-1] || Horizontal == mainboard[x][y-1] || L == mainboard[x][y-1] || F == mainboard[x][y-1])  && 
	   (x-1) >= 0 && (Dot == mainboard[x-1][y] || Vertical == mainboard[x-1][y] || F == mainboard[x-1][y] || Seven == mainboard[x-1][y]) &&
	   !((y+1) < len(mainboard[0]) && (Horizontal == mainboard[x][y+1] || Seven == mainboard[x][y+1] || J == mainboard[x][y+1])) &&
	   !((x+1) < len(mainboard) && (Vertical == mainboard[x+1][y] || L == mainboard[x+1][y] || J == mainboard[x+1][y])){
		return true
	}
	default:
		panic("tile is not correct!!")
	}
	return false
}

func try(mainboard [][]TILE, x, y int) (ans TILE){
	ans = TILE(0)
	if deduce(mainboard, Vertical, x, y){
		if ans != 0{
			return 0
		}
		ans = Vertical
	}
	if deduce(mainboard, Horizontal, x, y){
		if ans != 0{
			return 0
		}
		ans = Horizontal
	}
	if deduce(mainboard, F, x, y){
		if ans != 0{
			return 0
		}
		ans = F
	}
	if deduce(mainboard, Seven, x, y){
		if ans != 0{
			return 0
		}
		ans = Seven
	}
	if deduce(mainboard, L, x, y){
		if ans != 0{
			return 0
		}
		ans = L
	}
	if deduce(mainboard, J, x, y){
		if ans != 0{
			return 0
		}
		ans = J
	}
	return ans
}



func base(t TILE) int {
	switch t {
	case Vertical:
		return 2
	case Horizontal:
		return 3
	case F:
		return 5
	case Seven:
		return 7
	case L:
		return 11
	case J:
		return 13
	}
	return 0 // '#' and '.' cost nothing
}
func printTime(mainboard [][]TILE) int {
	total := 0
	for x := range mainboard {
		for y := range mainboard[x] {
			total += base(mainboard[x][y]) * (1 + x + 1000*y)
		}
	}
	return total
}
func Solve() {

	mainboard := [][]TILE{}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		mainboard = append(mainboard, []TILE(line))
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for {
		changed := false
		for i := range mainboard {
			for j := range mainboard[0] {
				if mainboard[i][j] == Dot {
					if ans := try(mainboard, i, j); ans != 0 {
						mainboard[i][j] = ans
						changed = true
					}
				}
			}
		}
		if !changed { break }
	}

	for i := 0; i < len(mainboard); i++{
		fmt.Println(string(mainboard[i]))
	}
	fmt.Println(printTime(mainboard))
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
