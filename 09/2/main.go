package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime/pprof"
)

type connectionType int

const (
    free connectionType = iota
    connect
    block
)

type solver struct {
    lines      [][]byte
    changes    []coord
    blockages  int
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

// The order of this map may not change during execution
var charToConnections = map[byte][4]connectionType{
    '|': {block, connect, block, connect},
    '-': {connect, block, connect, block},
    'F': {block, block, connect, connect},
    '7': {connect, block, block, connect},
    'L': {block, connect, connect, block},
    'J': {connect, connect, block, block},
}

var possibleValues [3 * 3 * 3 * 3][]byte
var powersOf3 = [4]int{1, 3, 9, 27}

func init() {
    for i := range possibleValues {
        c := [4]connectionType{}
        n := i

        for j := range c {
            c[j] = connectionType(n % 3)
            n /= 3
        }

        for char, connections := range charToConnections {
            ok := true

            for j := range c {
                if c[j] != free && c[j] != connections[j] {
                    ok = false
                    
                    break
                }
            }

            if ok {
                possibleValues[i] = append(possibleValues[i], char)
            }
        }
    }
}

func main() {
    f, err := os.Create("cpu.prof")

    if err != nil {
        panic(err)
    }
    
    defer f.Close()

    if err := pprof.StartCPUProfile(f); err != nil {
        panic(err)
    }

    defer pprof.StopCPUProfile()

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

	fmt.Println("Time:", getTimeToPrint(lines))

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

func (s *solver) set(c coord, v byte) bool {
    s.lines[c.x][c.y] = v
    s.changes = append(s.changes, c)

    return !s.hasCycles(c)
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
        return true
    }

    resetPoint := len(s.changes)

    for _, value := range s.getPossibleCellValues(unknown) {
        if s.set(unknown, value) && s.fillFixedCells(s.getNeighbours(unknown)) && s.repairCircuitBoard(unknown) {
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
                if !s.set(current, values[0]) {
                    return false
                }

                stack = append(stack, s.getNeighbours(current)...)
            }
        }
    }

    return true
}

func (s *solver) getNeighbours(c coord) []coord {
    neighbours := make([]coord, 0, len(offsets))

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
    i := 0
    
    for k, offset := range offsets {
        x, y := cell.x + offset.x, cell.y + offset.y

        if x < 0 || x >= len(s.lines) || y < 0 || y >= len(s.lines[0]) {
            i += int(block) * powersOf3[k]
        } else if char := s.lines[x][y]; char == '#' {
            i += int(block) * powersOf3[k]
        } else if char != '.' {
            i += int(charToConnections[char][(k + 2) % 4]) * powersOf3[k]
        }
    }

    return possibleValues[i]
}

func (s *solver) getUnknownCell(start coord) (coord, bool) {
    for d := 0; d <= len(s.lines) + len(s.lines[0]); d++ {
        for xDiagonal := -d; xDiagonal <= d; xDiagonal++ {
            x := start.x + xDiagonal

            if 0 <= x && x < len(s.lines) {
                rem := d - abs(xDiagonal)

                for _, yDiagonal := range [2]int{-rem, rem} {
                    y := start.y + yDiagonal

                    if 0 <= y && y < len(s.lines[0]) && s.lines[x][y] == '.' {
                        return coord{x, y}, true
                    }

                    if rem == 0 {
                        break
                    }
                }
            }
        }
    }

    return coord{}, false
}

func abs(a int) int {
	if a < 0 {
        return -a
    }

    return a
}

func (s *solver) hasCycles(start coord) bool {
    entrypoint := getEntrypoint(s.lines[start.x][start.y])

    current := start

    for i := 0; i < len(s.lines) * len(s.lines[0]) - s.blockages - 1; i++ {
        char := s.lines[current.x][current.y]

        if char == '.' {
            return false
        }

        for j, t := range charToConnections[char] {
            if j != entrypoint && t == connect {
                current.x += offsets[j].x
                current.y += offsets[j].y

                entrypoint = (j + 2) % 4

                if current == start {
                    return true
                }

                break
            }
        }
    }

    return false
}

func getEntrypoint(char byte) int {
    for i, t := range charToConnections[char] {
        if t == connect {
            return i
        }
    }

    panic("unreachable")
}

func getTimeToPrint(lines [][]byte) int {
    time := 0

    for i, line := range lines {
        for j, char := range line {
            if cost, ok := printTimes[char]; ok {
                time += cost * (1 + i + 1_000 * j)
            }
        }
    }

    return time
}
