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

type solver struct {
    lines     [][]byte
    changes   []coord
    blockages int
}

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

    if !solve(lines) {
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

func solve(lines [][]byte) bool {
    stack := []coord{}
    
    for i := range lines {
        for j := range lines[0] {
            if lines[i][j] == '.' {
                stack = append(stack, coord{i, j})
            }
        }
    }

    s := &solver{lines, []coord{}, countBlockages(lines)}
    
    if !s.fillFixedCells(stack) {
        return false
    }

    return s.repairCircuitBoard(coord{0, 0})
}

func (s *solver) set(c coord, v byte) {
    s.lines[c.x][c.y] = v
    s.changes = append(s.changes, c)
}

func (s *solver) undo(until int) {
    for _, change := range s.changes[until:] {
        s.lines[change.x][change.y] = '.'
    }

    s.changes = s.changes[:until]
}

func (s *solver) repairCircuitBoard(start coord) bool {
    unknown, ok := s.getUnknownCell(start)
    
    if !ok {
        return !s.hasCycles()
    }

    resetPoint := len(s.changes)

    for _, value := range s.getPossibleCellValues(unknown) {
        s.set(unknown, value)

        if s.fillFixedCells(s.getNeighbours(unknown)) && s.repairCircuitBoard(unknown) {
            return true
        }

        s.undo(resetPoint)
    }

    return false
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

func (s *solver) fillFixedCells(stack []coord) bool {
    for len(stack) > 0 {
        current := stack[len(stack) - 1]
        stack = stack[:len(stack) - 1]
        
        if s.lines[current.x][current.y] == '.' {
            values := s.getPossibleCellValues(current)
    
            switch len(values) {
            case 0:
                return false
            case 1:
                s.set(current, values[0])
                stack = append(stack, s.getNeighbours(current)...)
            }
        }
    }

    return true
}

func (s *solver) getNeighbours(c coord) []coord {
    neighbours := []coord{}

    for _, offset := range offsets {
        c := coord{c.x + offset.x, c.y + offset.y}

        if 0 <= c.x && c.x < len(s.lines) && 0 <= c.y && c.y < len(s.lines[0]) {
            if s.lines[c.x][c.y] == '.' {
                neighbours = append(neighbours, c)
            }
        }
    }

    return neighbours
}

func (s *solver) getPossibleCellValues(cell coord) []byte {
    c := [4]connectionType{}

    for k, offset := range offsets {
        x := cell.x + offset.x
        y := cell.y + offset.y

        if 0 <= x && x < len(s.lines) && 0 <= y && y < len(s.lines[0]) {
            char := s.lines[x][y]

            if char != '.' {
                c[k] = charToConnections[char][(k + 2) % 4]
            }
        } else {
            c[k] = block
        }
    }

    values := make([]byte, 0, 4)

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

func (s *solver) getUnknownCell(start coord) (coord, bool) {
    jStart := start.y
    
    for i := start.x; i < len(s.lines); i++ {
        for j := jStart; j < len(s.lines[0]); j++ {
            jStart = 0

            if s.lines[i][j] == '.' {
                return coord{i, j}, true
            }
        }
    }

    return coord{}, false
}

// TODO check this for sub solved parts too
func (s *solver) hasCycles() bool {
    currentLocation := coord{}
    entrypoint := -1

    outer:
    for i := range s.lines {
        for j, cell := range s.lines[i] {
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

    for i := 0; i < len(s.lines) * len(s.lines[0]) - s.blockages - 1; i++ {
        char := s.lines[currentLocation.x][currentLocation.y]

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
