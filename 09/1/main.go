package main

import (
	"bufio"
	"fmt"
	"os"
)

var printTimes = map[byte]int {
    '|': 2,
    '-': 3,
    'F': 5,
    '7': 7,
    'L': 11,
    'J': 13,
}

var charToConnections = map[byte]connections{
    '|': {false, true, false, true},
    '-': {true, false, true, false},
    'F': {false, false, true, true},
    '7': {true, false, false, true},
    'L': {false, true, true, false},
    'J': {true, true, false, false},
    '#': {false, false, false, false},
}

type connections struct {
    left   bool
    top    bool
    right  bool
    bottom bool
}

func main() {
	file, err := os.Open("input.txt")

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
                    c := connections{}
                    isLocked := connections{}

                    if j > 0 {
                        char := lines[i][j - 1]
                        c.left = charToConnections[char].right
                        isLocked.left = char != '.'
                    } else {
                        isLocked.left = true
                    }

                    if i > 0 {
                        char := lines[i - 1][j]
                        c.top = charToConnections[char].bottom
                        isLocked.top = char != '.'
                    } else {
                        isLocked.top = true
                    }

                    if j + 1 < len(lines[0]) {
                        char := lines[i][j + 1]
                        c.right = charToConnections[char].left
                        isLocked.right = char != '.'
                    } else {
                        isLocked.right = true
                    }
                
                    if i + 1 < len(lines) {
                        char := lines[i + 1][j]
                        c.bottom = charToConnections[char].top
                        isLocked.bottom = char != '.'
                    } else {
                        isLocked.bottom = true
                    }

                    var possibleValue byte
                    valid := true

                    for char, connection := range charToConnections {
                        if char != '#' &&
                            (!isLocked.left || c.left == connection.left) &&
                            (!isLocked.top || c.top == connection.top) &&
                            (!isLocked.right || c.right == connection.right) &&
                            (!isLocked.bottom || c.bottom == connection.bottom) {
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
