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

                    if j > 0 {
                        char := lines[i][j - 1]

                        if char != '.' {
                            c[0] = charToConnections[char][2]    
                        }
                    } else {
                        c[0] = block
                    }

                    if i > 0 {
                        char := lines[i - 1][j]
                        
                        if char != '.' {
                            c[1] = charToConnections[char][3]    
                        }
                    } else {
                        c[1] = block
                    }

                    if j + 1 < len(lines[0]) {
                        char := lines[i][j + 1]
                        
                        if char != '.' {
                            c[2] = charToConnections[char][0]    
                        }
                    } else {
                        c[2] = block
                    }
                
                    if i + 1 < len(lines) {
                        char := lines[i + 1][j]
                        
                        if char != '.' {
                            c[3] = charToConnections[char][1]    
                        }
                    } else {
                        c[3] = block
                    }

                    var possibleValue byte
                    valid := true

                    for char, connection := range charToConnections {
                        if char != '#' &&
                            (c[0] == free || c[0] == connection[0]) &&
                            (c[1] == free || c[1] == connection[1]) &&
                            (c[2] == free || c[2] == connection[2]) &&
                            (c[3] == free || c[3] == connection[3]) {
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
