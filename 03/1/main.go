package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := []string{}

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

    if err := scanner.Err(); err != nil {
        panic(err)
    }

    squareCount := 0

    for i, line := range lines {
        trees := []int{}

        for j, cell := range line {
            if cell == '#' {
                for _, tree := range trees {
                    length := j - tree
                    y := i + length

                    if y < len(lines) && lines[y][tree] == '#' && lines[y][j] == '#' {
                        squareCount++
                    }
                }

                trees = append(trees, j)
            }
        }
    }

    fmt.Println(squareCount)
}
