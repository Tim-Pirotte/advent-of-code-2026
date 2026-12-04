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

	instructionCount := 0

	for scanner.Scan() {
		line := scanner.Text()
		found := false

        for targetLength := 1; targetLength < len(line); targetLength++ {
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
				instructionCount += targetLength
				found = true
				break
			}
        }

		if !found {
			instructionCount += len(line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(instructionCount)
}
