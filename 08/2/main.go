package main

import (
	"fmt"
	"math"
)

func main() {
    seed := "rvjqnghc"
    start := 1239 + 100000000000000
    length := 16

    indices := make([]int, length)

    for i := range length {
        indices[i] = start + i - 1
    }

    changes := true

    for changes {
        changes = false
        
        for i, index := range indices {
            if index >= len(seed) {
                changes = true

                pos := index - len(seed)
                n0 := int((-1 + math.Sqrt(float64(1 + 8 * pos))) / 2)
                n1 := n0 + 1
                segmentPos := pos - n1 * (n1 - 1) / 2

                indices[i] = n0 + (n0 - segmentPos)
            }
        }
    }

    for _, index := range indices {
        fmt.Printf("%s", string(seed[index]))
    }
}
