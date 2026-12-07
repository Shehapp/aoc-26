package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Kind uint8

const (
	At Kind = iota
	From
	Between
)

type Node struct {
	Kind  Kind
	ch    []string
	value []int
}

func rec(root string, nodes map[string]Node) (int, int) {
	if nodes[root].Kind == At {
		return nodes[root].value[0], nodes[root].value[1]
	} else if nodes[root].Kind == From {
		x, y := rec(nodes[root].ch[0], nodes)
		return x + nodes[root].value[0], y + nodes[root].value[1]
	} else if nodes[root].Kind == Between {
		x, y := rec(nodes[root].ch[0], nodes)
		x2, y2 := rec(nodes[root].ch[1], nodes)
		return (x + x2) / 2, (y + y2) / 2
	}
	panic("unreachable!!")
}

func Solve() {
	nodes := map[string]Node{}

	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		fields := strings.Fields(line)
		name := fields[0]
		var curNode Node
		if fields[2] == "at" {
			parts := strings.Split(fields[3], ",")
			value1, _ := strconv.Atoi(parts[0])
			value2, _ := strconv.Atoi(parts[1])
			curNode = Node{Kind: At, ch: []string{}, value: []int{value1, value2}}
		} else if fields[3] == "from" {
			parts := strings.Split(fields[2], ",")
			value1, _ := strconv.Atoi(parts[0])
			value2, _ := strconv.Atoi(parts[1])
			curNode = Node{Kind: From, ch: []string{fields[4]}, value: []int{value1, value2}}
		} else if fields[2] == "between" {
			curNode = Node{Kind: Between, ch: []string{fields[3], fields[5]}}
		} else {
			panic("unreachable!!")
		}
		nodes[name] = curNode
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(rec("SHOVEL", nodes))
}
