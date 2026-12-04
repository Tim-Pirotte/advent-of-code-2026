package main

import (
	"fmt"
	"os"
	"unsafe"
)

func main() {
	data, err := os.ReadFile("input.txt")

	if err != nil {
		panic(err)
	}

	fmt.Println(implementationUnsafe(data))
}

func implementationBranched(data []byte) int {
    pos := 0
	result := 0

    loop:
	for _, b := range data {
		var n int

		switch b {
		case 'r':
			n = 0
		case 'o':
			n = 1
		case 'y':
			n = 2
		case 'g':
			n = 3
		case 'b':
			n = 4
		case 'v':
			n = 5
		default:
			break loop
		}

		if n <= pos {
			result += 6 - (pos - n)
		} else {
			result += n - pos
		}

		pos = n
	}

    return result
}

func implementationMod(data []byte) int {
    pos := 0
    result := 0

    loop:
    for _, b := range data {
        var n int
        
        switch b {
        case 'r':
            n = 0
        case 'o':
            n = 1
        case 'y':
            n = 2
        case 'g':
            n = 3
        case 'b':
            n = 4
        case 'v':
            n = 5
        default:
            break loop
        }

        result += (n - pos + 5) % 6 + 1
        pos = n
    }

    return result
}

func implementationUnsafe(data []byte) int {
    pos := 0
    result := 0

    loop:
    for _, b := range data {
        var n int
        
        switch b {
        case 'r':
            n = 0
        case 'o':
            n = 1
        case 'y':
            n = 2
        case 'g':
            n = 3
        case 'b':
            n = 4
        case 'v':
            n = 5
        default:
            break loop
        }

        condition := n <= pos
        branch := int(*(*byte)(unsafe.Pointer(&condition)))
        result += branch * (6 - (pos - n)) + (1 - branch) * (n - pos)

        pos = n
    }

    return result
}

func implementationInt(data []byte) int {
    pos := 0
    result := 0

    loop:
    for _, b := range data {
        var n int
        
        switch b {
        case 'r':
            n = 0
        case 'o':
            n = 1
        case 'y':
            n = 2
        case 'g':
            n = 3
        case 'b':
            n = 4
        case 'v':
            n = 5
        default:
            break loop
        }

        branch := 0

        if n <= pos {
            branch = 1
        }

        result += branch * (6 - (pos - n)) + (1 - branch) * (n - pos)

        pos = n
    }

    return result
}
