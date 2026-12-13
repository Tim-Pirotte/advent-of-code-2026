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

type coord struct {
    x int
    y int
}

var offsets = [4]coord{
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

    blockages := countBlockages(lines)
    _, ok := repairCircuitBoard(lines, blockages, coord{0, 0})

    if !ok {
        panic("no valid solution")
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

func repairCircuitBoard(lines [][]byte, blockages int, start coord) ([]coord, bool) {
    changes, ok := fillFixedCells(lines, start) 
    
    if !ok {
        return changes, false
    }

    unknown, ok := getUnknownCell(lines, start)
    
    if !ok {
        return changes, !hasCycles(lines, blockages)
    }
    
    values := getPossibleCellValues(lines, unknown)

    for _, value := range values {
        lines[unknown.x][unknown.y] = value
        furtherChanges, ok := repairCircuitBoard(lines, blockages, unknown)

        if ok {
            return nil, true
        }

        undo(lines, furtherChanges)
        undo(lines, []coord{unknown})
    }

    return changes, false
}

func countBlockages(lines [][]byte) int {
    blockedCount := 0

    for _, line := range lines {
        for _, char := range line {
            if char == '#' {
                blockedCount++
            }
        }
    }

    return blockedCount
}

func fillFixedCells(lines [][]byte, start coord) ([]coord, bool) {
    jStart := start.y
    stack := []coord{}
    changes := []coord{}

    for i := start.x; i < len(lines); i++ {
        for j := jStart; j < len(lines[0]); j++ {
            jStart = 0

            if lines[i][j] == '.' {
                stack = append(stack, coord{i, j})
            }
        }
    }

    for len(stack) > 0 {
        current := stack[len(stack) - 1]
        stack = stack[:len(stack) - 1]
        values := getPossibleCellValues(lines, current)
    
        switch len(values) {
        case 0:
            return nil, false
        case 1:
            lines[current.x][current.y] = values[0]
            changes = append(changes, current)

            for _, offset := range offsets {
                c := coord{current.x + offset.x, current.y + offset.y}

                if 0 <= c.x && c.x < len(lines) && 0 <= c.y && c.y < len(lines[0]) {
                    if lines[c.x][c.y] == '.' {
                        stack = append(stack, c)
                    }
                }
            }
        }
    }

    return changes, true
}

func getPossibleCellValues(lines [][]byte, cell coord) []byte {
    c := [4]connectionType{}

    for k, offset := range offsets {
        x := cell.x + offset.x
        y := cell.y + offset.y

        if 0 <= x && x < len(lines) && 0 <= y && y < len(lines[0]) {
            char := lines[x][y]

            if char != '.' {
                c[k] = charToConnections[char][(k + 2) % 4]
            }
        } else {
            c[k] = block
        }
    }

    values := []byte{}

    for char, connection := range charToConnections {
        v := char != '#'

        for k := range c {
            if !v {
                break
            }
            
            v = v && (c[k] == free || c[k] == connection[k])  
        }

        if v {
            values = append(values, char)
        }
    }

    return values
}

func getUnknownCell(lines [][]byte, start coord) (coord, bool) {
    jStart := start.y
    
    for i := start.x; i < len(lines); i++ {
        for j := jStart; j < len(lines[0]); j++ {
            jStart = 0

            if lines[i][j] == '.' {
                return coord{i, j}, true
            }
        }
    }

    return coord{}, false
}

func hasCycles(lines [][]byte, blockages int) bool {
    currentLocation := coord{}
    entrypoint := -1

    outer:
    for i := range lines {
        for j, cell := range lines[i] {
            if cell != '#' {
                currentLocation.x = i
                currentLocation.y = j
                
                for i, t := range charToConnections[cell] {
                    if t == connect {
                        entrypoint = i
                    }
                }

                break outer
            }
        }
    }

    // All #
    if entrypoint == -1 {
        return false
    }

    seen := map[coord]bool{currentLocation: true}

    for i := 0; i < len(lines) * len(lines[0]) - blockages - 1; i++ {
        char := lines[currentLocation.x][currentLocation.y]

        for j, t := range charToConnections[char] {
            if j != entrypoint && t == connect {
                currentLocation.x += offsets[j].x
                currentLocation.y += offsets[j].y

                entrypoint = (j + 2) % 4

                if _, ok := seen[currentLocation]; ok {
                    return true
                }

                seen[currentLocation] = true

                break
            }
        }
    }

    return false
}

func undo(lines [][]byte, changes []coord) {
    for _, change := range changes {
        lines[change.x][change.y] = '.'
    }
}
