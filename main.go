package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"plugin"
	"strconv"
	"strings"
)

func main() {
	day, part, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if part == 0 {
		part, err = findOnlyPart(day)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	}

	if err := run(day, part); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseArgs(args []string) (int, int, error) {
	var dayArg, partArg string
	switch {
	case len(args) == 2 && args[0] == "day":
		dayArg = args[1]
	case len(args) == 2:
		dayArg, partArg = args[0], args[1]
	case len(args) == 4 && args[0] == "day" && args[2] == "part":
		dayArg, partArg = args[1], args[3]
	default:
		return 0, 0, fmt.Errorf("usage: aoc-26 <day> <part> (or: aoc-26 day <day> part <part>)")
	}

	day, err := strconv.Atoi(dayArg)
	if err != nil || day < 1 || day > 30 {
		return 0, 0, fmt.Errorf("day must be a number from 1 to 30")
	}
	if partArg == "" {
		return day, 0, nil
	}
	part, err := strconv.Atoi(partArg)
	if err != nil || part < 1 {
		return 0, 0, fmt.Errorf("part must be a positive number")
	}
	return day, part, nil
}

func findOnlyPart(day int) (int, error) {
	entries, err := os.ReadDir(fmt.Sprintf("day0x%02d", day))
	if err != nil {
		return 0, fmt.Errorf("read day %d directory: %w", day, err)
	}

	parts := make([]int, 0, 1)
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "part_") {
			continue
		}
		part, err := strconv.Atoi(strings.TrimPrefix(entry.Name(), "part_"))
		if err == nil && part > 0 {
			parts = append(parts, part)
		}
	}
	switch len(parts) {
	case 0:
		return 0, fmt.Errorf("day %d has no parts", day)
	case 1:
		return parts[0], nil
	default:
		return 0, fmt.Errorf("day %d has multiple parts; specify one, for example: aoc-26 day %d part %d", day, day, parts[0])
	}
}

func run(day, part int) error {
	dayDir := fmt.Sprintf("day0x%02d", day)
	packagePath := fmt.Sprintf("./%s/part_%d", dayDir, part)

	tempDir, err := os.MkdirTemp("", "aoc-26-plugin-*")
	if err != nil {
		return fmt.Errorf("create temporary plugin directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	pluginPath := filepath.Join(tempDir, "solver.so")
	buildArgs := []string{"build", "-buildmode=plugin"}
	if os.Getenv("AOC_DEBUG") == "1" {
		buildArgs = append(buildArgs, "-gcflags=all=-N -l")
	}
	buildArgs = append(buildArgs, "-o", pluginPath, packagePath)
	build := exec.Command("go", buildArgs...)
	if output, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build solver for day %d part %d: %w\n%s", day, part, err, output)
	}

	loaded, err := plugin.Open(pluginPath)
	if err != nil {
		return fmt.Errorf("load solver for day %d part %d: %w", day, part, err)
	}
	symbol, err := loaded.Lookup("Solve")
	if err != nil {
		return fmt.Errorf("day %d part %d does not export Solve: %w", day, part, err)
	}
	solve, ok := symbol.(func())
	if !ok {
		return fmt.Errorf("day %d part %d exports Solve with the wrong signature; want func()", day, part)
	}

	if err := os.Chdir(dayDir); err != nil {
		return fmt.Errorf("open working directory %q: %w", dayDir, err)
	}
	solve()
	return nil
}
