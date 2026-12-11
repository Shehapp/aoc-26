package main

import (
	"aoc-26/internal/input"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Op uint8

const (
	OpAdd Op = iota
	OpSubInv
)

type Cond uint8

const (
	CondNone Cond = iota
	CondGt
	CondLt
)

type Instruction struct {
	Op        Op
	Val       int64
	Cond      Cond
	Threshold int64
}

const INF int64 = math.MaxInt64

func apply(Op Op, f, s int64) int64 {
	if f == INF || f == -INF {
		if Op == OpAdd {
			return f
		}
		return -f
	}
	if Op == OpAdd {
		return s + f
	} else {
		return s - f
	}
}

var mp = map[[3]int64]int{}

func rec(i int, start int64, end int64, instructions []Instruction) int {
	if start > end{
		start, end = end, start
	}
	if i >= len(instructions) {
		if start <= 2026 && end >= 2026 {
			return 1
		}
		return 0
	}

	v, exists := mp[[3]int64{int64(i), start, end}]
	if exists{
		return v
	}
	if instructions[i].Cond == CondNone {
		mp[[3]int64{int64(i), start, end}] = rec(i+1, apply(instructions[i].Op, start, instructions[i].Val), apply(instructions[i].Op, end, instructions[i].Val), instructions)
		goto Done
	}else if instructions[i].Cond == CondLt{
		if start >= instructions[i].Threshold{
			mp[[3]int64{int64(i), start, end}] = rec(i+1, start, end, instructions)
			goto Done
		}else if end < instructions[i].Threshold{
			mp[[3]int64{int64(i), start, end}] = rec(i+1, apply(instructions[i].Op, start, instructions[i].Val), apply(instructions[i].Op, end, instructions[i].Val), instructions)
			goto Done
		}
		one := rec(i+1, apply(instructions[i].Op, start, instructions[i].Val), apply(instructions[i].Op, instructions[i].Threshold - 1, instructions[i].Val), instructions)
		two := rec(i+1, instructions[i].Threshold , end, instructions)
		mp[[3]int64{int64(i), start, end}] =  one + two
		goto Done
	}else{
		if end <= instructions[i].Threshold{
			mp[[3]int64{int64(i), start, end}] = rec(i+1, start, end, instructions)
			goto Done
		}else if start > instructions[i].Threshold{
			mp[[3]int64{int64(i), start, end}] = rec(i+1, apply(instructions[i].Op, start, instructions[i].Val), apply(instructions[i].Op, end, instructions[i].Val), instructions)
			goto Done
		}
		one := rec(i+1, apply(instructions[i].Op, instructions[i].Threshold + 1, instructions[i].Val), apply(instructions[i].Op, end, instructions[i].Val), instructions)
		two := rec(i+1, start, instructions[i].Threshold, instructions)
		mp[[3]int64{int64(i), start, end}] =  one + two
		goto Done
	}

	Done:
	return mp[[3]int64{int64(i), start, end}] 
}

func Solve() {

	instructions := []Instruction{}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		fields := strings.Fields(line)
		instruction := Instruction{}

		if "acc" == fields[2] {
			temp := fields[2]
			fields[2] = fields[4]
			fields[4] = temp
			if "-" == fields[3] {
				fields[3] = "-"
			}
		}

		instruction.Val, _ = strconv.ParseInt(fields[2], 10, 64)
		if "+" == fields[3] {
			instruction.Op = OpAdd
		} else {
			instruction.Op = OpSubInv
		}

		if len(fields) > 5 {
			if ">" == fields[7] {
				instruction.Cond = CondGt
			} else {
				instruction.Cond = CondLt
			}
			instruction.Threshold, _ = strconv.ParseInt(fields[8], 10, 64)
		}
		instructions = append(instructions, instruction)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(rec(0, -INF, INF, instructions))


}
