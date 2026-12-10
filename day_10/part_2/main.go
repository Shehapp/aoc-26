package main

import (
	"aoc-26/internal/input"
	"container/heap"
	"fmt"
	"os"
)

type Corrds struct {
	x [13]int
	y [13]int
}

type Big struct {
	cur    int
	depth  int
	guess  int
	coords Corrds
}

type BigQueue []Big

func (q BigQueue) Len() int { return len(q) }
func (q BigQueue) Less(i, j int) bool {
	if q[i].depth+q[i].guess != q[j].depth+q[j].guess {
		return q[i].depth+q[i].guess < q[j].depth+q[j].guess
	}
	return q[i].guess < q[j].guess
}
func (q BigQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *BigQueue) Push(value any) {
	*q = append(*q, value.(Big))
}
func (q *BigQueue) Pop() any {
	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last
}

var x [4]int = [4]int{1, -1, 0, 0}
var y [4]int = [4]int{0, -0, 1, -1}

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

	que := []Big{}
	curQue := Big{}
	for i:= 0; i < len(lake); i++{
		if len(lake[i]) == 0{
			que = append(que, curQue)
			curQue = Big{}
		}
		for j := 0; j < len(lake[i]); j++ {
			if '@' == lake[i][j] {
				curQue.coords.x[curQue.cur] = i
				curQue.coords.y[curQue.cur] = j
				curQue.cur++
				lake[i][j] = '.'
			}
		}
	}
	que = append(que, curQue)

	goals := [][2]int{}
	for row := range lake {
		for col, cell := range lake[row] {
			if cell == 'S' {
				goals = append(goals, [2]int{row, col})
			}
		}
	}
	heuristic := func(coords Corrds, cur int) int {
		lowerBound := 0
		for marker := 0; marker < cur; marker++ {
			nearest := int(^uint(0) >> 1)
			for _, goal := range goals {
				distance := abs(int(coords.x[marker])-goal[0]) + abs(int(coords.y[marker])-goal[1])
				if distance < nearest {
					nearest = distance
				}
			}
			if nearest > lowerBound {
				lowerBound = nearest
			}
		}
		return lowerBound
	}

	valid := func(i int, cor Corrds, j int) byte {
		if cor.x[j]+x[i] >= 0 && cor.x[j]+x[i] < len(lake) && cor.y[j]+y[i] >= 0 && cor.y[j]+y[i] < len(lake[cor.x[j]+x[i]]) && (lake[cor.x[j]+x[i]][cor.y[j]+y[i]] == '.' || lake[cor.x[j]+x[i]][cor.y[j]+y[i]] == 'S') {
			return lake[cor.x[j]+x[i]][cor.y[j]+y[i]]
		}
		return byte('x')
	}

	newBig := func(i int, big Big) Big {
		newBig := big
		newBig.depth++
		for k := 0; k < big.cur; k++ {
			if big.coords.x[k]+x[i] >= 0 && big.coords.x[k]+x[i] < len(lake) && big.coords.y[k]+y[i] >= 0 && big.coords.y[k]+y[i] < len(lake[big.coords.x[k]+x[i]]) && (lake[big.coords.x[k]+x[i]][big.coords.y[k]+y[i]] == '.' || lake[big.coords.x[k]+x[i]][big.coords.y[k]+y[i]] == 'S') {
				newBig.coords.x[k] += x[i]
				newBig.coords.y[k] += y[i]
			}
		}
		return newBig
	}

	ans := 1
	for j := 0; j < len(que); j++ {
		start := que[j]
		start.guess = heuristic(start.coords, start.cur)
		bQue := &BigQueue{start}
		heap.Init(bQue)
		bestDepth := map[Corrds]int{start.coords: 0}
		closed := map[Corrds]struct{}{}
		found := false
		for bQue.Len() > 0 {
			cur := heap.Pop(bQue).(Big)
			if bestDepth[cur.coords] != cur.depth {
				continue
			}
			if _, visited := closed[cur.coords]; visited {
				continue
			}
			closed[cur.coords] = struct{}{}

			s := 0
			for k := 0; k < cur.cur; k++ {
				if lake[cur.coords.x[k]][cur.coords.y[k]] == 'S' {
					s++
				}
			}
			if s == cur.cur {
				ans *= cur.depth
				found = true
				break
			}

			for i := 0; i < 4; i++ {
				d, s := 0, 0
				for k := 0; k < cur.cur; k++ {
					cr := valid(i, cur.coords, k)
					if '.' == cr {
						d++
					} else if 'S' == cr {
						s++
					}
				}
				if s == cur.cur {
					ans *= cur.depth + 1
					found = true
					break
				}

				temp := newBig(i, cur)
				nextDepth := cur.depth + 1
				if previousDepth, exists := bestDepth[temp.coords]; exists && previousDepth <= nextDepth {
					continue
				}
				if s+d > 0 {
					temp.guess = heuristic(temp.coords, temp.cur)
					bestDepth[temp.coords] = nextDepth
					delete(closed, temp.coords)
					heap.Push(bQue, temp)
				}
			}
			if found {
				break
			}
		}
	}

	fmt.Println(ans)
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
