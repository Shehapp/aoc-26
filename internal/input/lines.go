package input

import (
	"bufio"
	"os"
)

func WalkFile(path string, callback func(lineNum int, line string) error) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	lineNum := 0
	for scanner.Scan() {
		lineNum++

		if err := callback(lineNum, scanner.Text()); err != nil {
			return err
		}
	}

	return scanner.Err()
}
