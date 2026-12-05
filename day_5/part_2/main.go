package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strconv"
	"strings"
)


type Opt uint8

const (
	Append Opt = iota
	Multiply
	Divide
	Replace
	Oct
	Bksp
)

type Cmd struct {
	Opt   Opt
	Value []int
	Display string
}

func apply(cmd Cmd, value int) int{
	switch cmd.Opt {
	case Append:
		return value*10 + cmd.Value[0]
	case Multiply:
		return value * cmd.Value[0]
	case Divide:
		return value / cmd.Value[0]
	case Replace:
		res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(cmd.Value[0]), strconv.Itoa(cmd.Value[1])))
		return res
	case Oct:
		res, _ := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		return res
	case Bksp: 
		return value/10
	default:
		os.Exit(1)
	}
	return 0
}


func rec(cur int, cmds []Cmd, mp map[int]struct{}){
	if cur > 9999{
		return
	}
	_, exist := mp[cur]
	if exist{
		return
	}
	mp[cur] = struct{} {}
	for _, v := range cmds{
		rec(apply(v, cur), cmds, mp)
	}
}


func Solve() {


	var cmds []Cmd
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		
		tokens := strings.Fields(line)
		cmds = make([]Cmd, 0, len(tokens))

		for _, tok := range tokens {
			cur := strings.TrimPrefix(tok, "[")
			cur = strings.TrimSuffix(cur, "]")

			switch {
			case cur == "oct":
				cmds = append(cmds, Cmd{Opt: Oct, Display: tok})

			case cur == "bksp":
				cmds = append(cmds, Cmd{Opt: Bksp, Display: tok})

			case strings.HasPrefix(cur, "*"):
				n, _ := strconv.Atoi(cur[1:])
				cmds = append(cmds, Cmd{Opt: Multiply, Value: []int{n}, Display: tok})

			case strings.HasPrefix(cur, "/"):
				n, _ := strconv.Atoi(cur[1:])
				cmds = append(cmds, Cmd{Opt: Divide, Value: []int{n}, Display: tok})

			case strings.Contains(cur, "->"):
				parts := strings.Split(cur, "->")
				from, _ := strconv.Atoi(parts[0])
				to, _ := strconv.Atoi(parts[1])
				cmds = append(cmds, Cmd{Opt: Replace, Value: []int{from, to}, Display: tok})

			default:
				n, _ := strconv.Atoi(cur)
				cmds = append(cmds, Cmd{Opt: Append, Value: []int{n}, Display: tok})
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	mp := map[int]struct{} {}
	rec(0, cmds, mp)

	ans := 0
	for k, _ := range mp {
		ans += k
	}
	fmt.Println(ans)

}