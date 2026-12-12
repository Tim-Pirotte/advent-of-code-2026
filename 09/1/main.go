package main

import (
	"bufio"
	"fmt"
	"os"
)

type connectionType int

const (
    free connectionType = iota
    connect
    block
)

type offset struct {
    x int
    y int
}

var offsets = [4]offset{
    {0, -1},
    {-1, 0},
    {0, 1},
    {1, 0},
}

var printTimes = map[byte]int {
    '|': 2,
    '-': 3,
    'F': 5,
    '7': 7,
    'L': 11,
    'J': 13,
}

var charToConnections = map[byte][4]connectionType{
    '|': {block, connect, block, connect},
    '-': {connect, block, connect, block},
    'F': {block, block, connect, connect},
    '7': {connect, block, block, connect},
    'L': {block, connect, connect, block},
    'J': {connect, connect, block, block},
    '#': {block, block, block, block},
}

func main() {
	file, err := os.Open("test_input.txt")

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := [][]byte{}

	for scanner.Scan() {
		lines = append(lines, []byte(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
    
    changed := true

    for changed {
        changed = false

        for i := range lines {
            for j := range lines[i] {
                if lines[i][j] == '.' {
                    c := [4]connectionType{}

                    for k, offset := range offsets {
                        x := i + offset.x
                        y := j + offset.y

                        if 0 <= x && x < len(lines) && 0 <= y && y < len(lines[0]) {
                            char := lines[x][y]

                            if char != '.' {
                                c[k] = charToConnections[char][(k + 2) % 4]
                            }
                        } else {
                            c[k] = block
                        }
                    }

                    var possibleValue byte
                    valid := true

                    for char, connection := range charToConnections {
                        v := char != '#'

                        for k := range c {
                            if !v {
                                break
                            }
                            
                            v = v && (c[k] == free || c[k] == connection[k])  
                        }

                        if v {
                            if possibleValue == 0 {
                                possibleValue = char
                            } else {
                                valid = false

                                break
                            }
                        }
                    }

                    if valid && possibleValue != 0 {
                        changed = true
                        lines[i][j] = possibleValue
                    }
                }
            }
        }
    }

    time := 0

    for i, line := range lines {
        for j, char := range line {
            if cost, ok := printTimes[char]; ok {
                time += cost * (1 + i + 1_000 * j)
            }
        }
    }

	fmt.Println("Time:", time)

    for _, line := range lines {
        fmt.Println(string(line))
    }
}
