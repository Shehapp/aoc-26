package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strings"
	"strconv"
)


type Node struct{
	num int
	depth int
}


func Solve() {
	mp := map[int][]int{}

	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		parts := strings.Split(line, "-")
		u,_:= strconv.Atoi(parts[0])
		parts = strings.Split(parts[1], ",")
		for _,v := range parts{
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
	for k,v := range mp{
		if len(v) == 2{
			que := []Node{Node{num: k, depth: 0}}
			vis := map[int]struct{} {}
			dep := map[int]int{}
			for len(que) > 0{
				cur := que[0]
				que = que[1:]
				vis[cur.num] = struct{}{}
				for _, ch := range mp[cur.num]{
					_, exists := vis[ch]
					if exists{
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

	for k,_ := range mp{
		if arr[0][k] == arr[1][k] && arr[1][k] == arr[2][k] && arr[2][k] == arr[3][k] {
			fmt.Println(k)
		}
	}
	
}