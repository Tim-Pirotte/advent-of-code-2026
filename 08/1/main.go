package main

import (
	"fmt"
	"slices"
)

func main() {
    seed := "rvjqnghc"
    start := 1239
    length := 16

    sequence := seed
    n := 0

    for len(sequence) < start - 1 + length {
        next := []byte(sequence[n:n + n + 1])
        slices.Reverse(next)
        sequence += string(next)        
        
        n++
    }

    fmt.Println(sequence[start - 1:start - 1 + length])
}
