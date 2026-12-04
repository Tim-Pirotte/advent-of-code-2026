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

	instructionCount := 0

	for _, line := range lines {
        smallestValidLength := len(line)

        for targetLength := len(line) - 1; targetLength > 0; targetLength-- {
            filled := make([]rune, targetLength)
			valid := true

            for i, c := range line {
                if c != '?' {
                    pos := i % targetLength

					if filled[pos] != rune(0) && filled[pos] != c {
						valid = false
						break
					}

					filled[pos] = c
                }
            }

			if valid {
				smallestValidLength = targetLength
			}
        }

        instructionCount += smallestValidLength
	}

	fmt.Println(instructionCount)
}
