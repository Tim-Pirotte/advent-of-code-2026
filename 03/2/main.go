package main

import (
	"bufio"
	"fmt"
	"os"
)

type cell struct {
    x int
    y int
}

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
    trees := []cell{}

    xLen := len(lines)
	yLen := len(lines[0])

	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				for _, tree := range trees {
                    if tree.y >= j {
                        x := i - tree.x
                        y := tree.y - j
                        
                        x1 := tree.x + y
                        y1 := tree.y + x

                        x2 := i + y
                        y2 := j + x

                        if x1 < xLen && y1 < yLen && x2 < xLen && y2 < yLen && 
							lines[x1][y1] == '#' && lines[x2][y2] == '#' {
								squareCount++
						}
                    }
				}

				trees = append(trees, cell{i, j})
			}
		}
	}

	fmt.Println(squareCount)
}