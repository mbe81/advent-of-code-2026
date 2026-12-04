package input

import (
	"bufio"
	"log"
	"os"
)

func ReadMatrix(filename string) [][]rune {
	var matrix [][]rune

	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue // skip blank lines, e.g. a trailing newline
		}
		matrix = append(matrix, []rune(line))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return matrix
}
