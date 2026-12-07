package main

import (
	"aoc-26/internal/input"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gonum.org/v1/gonum/mat"
)

const rowSize int = 1_000

func getId(val string, ids map[string]int) int {
	_, exists := ids[val]
	if !exists {
		ids[val] = len(ids)
	}
	return ids[val]
}

func Solve() {

	b := [2][]int{}
	rows := [][rowSize]int{}
	ids := map[string]int{}
	err := input.WalkFile("input.txt", func(lineNum int, line string) error {
		fields := strings.Fields(line)
		name := fields[0]
		if fields[2] == "at" {
			// p = (1,1)
			parts := strings.Split(fields[3], ",")
			value1, _ := strconv.Atoi(parts[0])
			value2, _ := strconv.Atoi(parts[1])

			b[0] = append(b[0], value1)
			b[1] = append(b[1], value2)

			row := [rowSize]int{}
			row[getId(name, ids)] = 1
			rows = append(rows, row)
		} else if fields[3] == "from" {
			// p - d= (1,1)
			parts := strings.Split(fields[2], ",")
			value1, _ := strconv.Atoi(parts[0])
			value2, _ := strconv.Atoi(parts[1])

			b[0] = append(b[0], value1)
			b[1] = append(b[1], value2)

			row := [rowSize]int{}
			row[getId(name, ids)] = 1
			row[getId(fields[4], ids)] = -1
			rows = append(rows, row)
		} else if fields[2] == "between" {
			// p = (a+b)/2
			//2p = a + b
			// a + b - 2p = 0
			row := [rowSize]int{}
			row[getId(name, ids)] = -2
			row[getId(fields[3], ids)] = 1
			row[getId(fields[5], ids)] = 1
			rows = append(rows, row)
			b[0] = append(b[0], 0)
			b[1] = append(b[1], 0)
		} else {
			panic("unreachable!!")
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	a := mat.NewDense(len(rows), len(ids), nil)
	rhs := mat.NewDense(len(rows), 2, nil)
	for i, row := range rows {
		for j := 0; j < len(ids); j++ {
			a.Set(i, j, float64(row[j]))
		}
		rhs.Set(i, 0, float64(b[0][i]))
		rhs.Set(i, 1, float64(b[1][i]))
	}

	var svd mat.SVD
	if ok := svd.Factorize(a, mat.SVDFull); !ok {
		os.Exit(1)
	}
	
	var solution mat.Dense
	svd.SolveTo(&solution, rhs, svd.Rank(1e-12))

	fmt.Printf("SHOVEL: (%g, %g)\n", solution.At(ids["X"], 0), solution.At(ids["X"], 1))

}
