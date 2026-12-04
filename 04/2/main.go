package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
    
    if err != nil {
        panic(err)
    }

	line := strings.ReplaceAll(string(data), "\n", "")
	line = strings.ReplaceAll(line, "\r", "")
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
			fmt.Println(targetLength)
			found = true
			break
		}
	}

	if !found {
		fmt.Println(len(line))
	}
}
