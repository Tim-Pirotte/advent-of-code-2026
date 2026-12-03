package main

import (
	"fmt"
	"os"
	"unsafe"
)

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

    result := 0

    for _, b := range data {
        if n, ok := colors[b]; ok {
            condition := n <= pos
            branch := int(*(*byte)(unsafe.Pointer(&condition)))

            result += branch * (6 - (pos - n)) + (1 - branch) * (n - pos)

            pos = n
        } else {
            break
        }        
    }

    fmt.Println(result)
}
