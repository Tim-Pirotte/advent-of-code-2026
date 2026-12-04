package main

import (
	"fmt"
	"os"
	"strings"
	"runtime/pprof"
)

func main() {
	f, err := os.Create("cpu.prof")

	if err != nil {
		panic(err)
	}

	defer f.Close()

	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}

	defer pprof.StopCPUProfile()

	data, err := os.ReadFile("input.txt")
    
    if err != nil {
        panic(err)
    }

	line := strings.ReplaceAll(string(data), "\n", "")
	line = strings.ReplaceAll(line, "\r", "")
	found := false

	for targetLength := 1; targetLength < len(line); targetLength++ {
		// We could prefil the first targetLength characters to avoid the % and the checks
		// but the program is already so fast that only reading the file shows up on the profiler.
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
