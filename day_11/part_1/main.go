package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strings"
	"strconv"
)

type Op uint8

const (
	OpAdd    Op = iota 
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
func Solve() {

	instructions := []Instruction{}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		fields := strings.Fields(line)
		instruction := Instruction{}

		if "acc" == fields[2]{
			temp := fields[2]
			fields[2] = fields[4]
			fields[4] = temp
			if "-" == fields[3]{
				fields[3] = "-"
			} 
		}

		instruction.Val, _ = strconv.ParseInt(fields[2], 10, 64)
		if "+" == fields[3]{
			instruction.Op = OpAdd
		}else{
			instruction.Op = OpSubInv
		}

		if len(fields) > 5{
			if ">" == fields[7]{
				instruction.Cond = CondGt
			}else {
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


	start := int64(2026)

	for _, v := range instructions{
		if (v.Cond == CondGt && start <= v.Threshold) || (v.Cond == CondLt && start >= v.Threshold) {
			continue
		}
		if v.Op == OpAdd{
			start += v.Val
		}else {
			start = v.Val - start
		}
	}

	fmt.Println(start)

	
}