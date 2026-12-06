package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Node struct {
	num   int
	depth int
}

type Coord struct {
	num int
	x   int
	y   int
}

func check(x_opt int, y_opt int, given [3]Coord, relative [2]Coord) bool {
	return given[0].x+x_opt*relative[0].x == given[1].x && given[0].y+y_opt*relative[0].y == given[1].y &&
		given[0].x+x_opt*relative[1].x == given[2].x && given[0].y+y_opt*relative[1].y == given[2].y
}

func Solve() {
	mp := map[int][]int{}

	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		parts := strings.Split(line, "-")
		u, _ := strconv.Atoi(parts[0])
		parts = strings.Split(parts[1], ",")
		for _, v := range parts {
			vv, _ := strconv.Atoi(v)
			mp[u] = append(mp[u], vv)
			mp[vv] = append(mp[vv], u)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	arr := []map[int]int{}
	for k, v := range mp {
		if len(v) == 2 {
			que := []Node{Node{num: k, depth: 0}}
			vis := map[int]struct{}{}
			dep := map[int]int{}
			for len(que) > 0 {
				cur := que[0]
				que = que[1:]
				vis[cur.num] = struct{}{}
				for _, ch := range mp[cur.num] {
					_, exists := vis[ch]
					if exists {
						continue
					}
					vis[ch] = struct{}{}
					dep[ch] = cur.depth + 1
					que = append(que, Node{num: ch, depth: dep[ch]})
				}
			}
			arr = append(arr, dep)
		}
	}

	var mid int
	for k, _ := range mp {
		if arr[0][k] == arr[1][k] && arr[1][k] == arr[2][k] && arr[2][k] == arr[3][k] {
			mid = k
			break
		}
	}

	pair := []int{}
	for _, ch := range mp[mid] {
		for i := 0; i < 4; i++ {
			if arr[i][mid] < arr[i][ch] {
				pair = append(pair, i)
			}
		}
		break
	}

	que := []Coord{Coord{num: 1, x: 0, y: 0}}
	vis := map[int]struct{}{}
	dep := map[int]Coord{}
	for len(que) > 0 {
		cur := que[0]
		que = que[1:]
		vis[cur.num] = struct{}{}
		for _, ch := range mp[cur.num] {
			_, exists := vis[ch]
			if exists {
				continue
			}
			vis[ch] = struct{}{}
			coor := cur
			coor.num = ch
			if arr[pair[0]][cur.num] < arr[pair[0]][ch] && arr[pair[1]][cur.num] < arr[pair[1]][ch] {
				coor.x++
			} else if arr[pair[0]][cur.num] > arr[pair[0]][ch] && arr[pair[1]][cur.num] > arr[pair[1]][ch] {
				coor.x--
			} else if arr[pair[0]][cur.num] < arr[pair[0]][ch] && arr[pair[1]][cur.num] > arr[pair[1]][ch] {
				coor.y--
			} else {
				coor.y++
			}

			dep[ch] = coor
			que = append(que, coor)
		}
	}

	given    := [3]Coord{{num: 1, x: 47, y: 30}, {num: 2, x: 29, y: 59}, {num: 3, x: 56, y: 35}}
	relative := [2]Coord{dep[2], dep[3]}
	y := 2026
	if check(1, -1, given, relative){
		fmt.Println(given[0].x + dep[y].x,",", given[0].y + -dep[y].y)
	}else if check(-1, 1, given, relative){
		fmt.Println(given[0].x + -dep[y].x,",", given[0].y + dep[y].y)

	}else if check(1, 1, given, relative){
		fmt.Println(given[0].x + dep[y].x,",", given[0].y + dep[y].y)

	}else if check(-1, -1, given, relative){
		fmt.Println(given[0].x + -dep[y].x,",", given[0].y + -dep[y].y)
	}else{
		panic("NO SOL!!!")
	}

}
