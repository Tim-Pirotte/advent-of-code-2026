package main

import (
	"fmt"
	"os"
	"slices"
)

// ((nextIndex - currIndex + patternLength - 1) % patterbLength) + 1
// Maybe start from 1

func main() {
    colors := map[byte]int {
        'r': 0,
        'o': 1,
        'y': 2,
        'g': 3,
        'b': 4,
        'v': 5,
    }

    pos := 0

    data, err := os.ReadFile("input.txt")
    
    if err != nil {
        panic(err)
    }

    slices.SortFunc(data, func(a, b byte) int { return mod(colors[b] - 1, 6) - mod(colors[a] - 1, 6) })

    result := 0

    for _, b := range data {
        if n, ok := colors[b]; ok {
            if n <= pos {
                result += 6 - (pos - n)
            } else {
                result += n - pos
            }

            pos = n
        } else {
            break
        }        
    }

    fmt.Println(result)
}

func mod(a, n int) int {
    return ((a % n) + n) % n
}
