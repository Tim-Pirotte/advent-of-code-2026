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
    lines      [][]byte
    changes    []change
    parents    []int
    sizes      []int
    history    []int
    lineLength int
}

type change struct {
    c          coord
    resetPoint int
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

var charToConnectionsTable [256][4]connectionType

var possibleValues [3 * 3 * 3 * 3][]byte
var powersOf3 = [4]int{1, 3, 9, 27}

func init() {
    for char, connections := range charToConnections {
        charToConnectionsTable[char] = connections
    }

    charToConnectionsTable['#'] = [4]connectionType{block, block, block, block}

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
    blockages := 0

    for i := range lines {
        for j := range lines[0] {
            switch lines[i][j] {
            case '.':
                stack = append(stack, coord{i, j})
            case '#':
                blockages++
            }
        }
    }

    size := len(lines) * len(lines[0])
    s := &solver{lines, []change{}, make([]int, size), make([]int, size), []int{}, size - blockages}
    
    for i := range s.parents {
        s.parents[i] = i
        s.sizes[i] = 1
    }

    for i := range lines {
        for j := range lines[0] {
            for _, k := range [2]int{2, 3} {
                if charToConnectionsTable[lines[i][j]][k] == connect {
                    x := i + offsets[k].x
                    y := j + offsets[k].y
                    
                    if x < len(lines) && y < len(lines[0]) && s.lines[x][y] != '.' {
                        if !s.union(i * len(lines[0]) + j, x * len(lines[0]) + y) {
                            return false
                        }
                    }
                }
            }
        }
    }

    if !s.fillFixedCells(stack) {
        return false
    }

    return s.repairCircuitBoard(coord{0, 0})
}

func (s *solver) find(i int) int {
    for s.parents[i] != i {
        i = s.parents[i]
    }

    return i
}

func (s *solver) union(a, b int) bool {
    parentA := s.find(a)
    parentB := s.find(b)

    if parentA == parentB {
        return s.sizes[parentA] == s.lineLength
    }

    if s.sizes[parentA] < s.sizes[parentB] {
        parentA, parentB = parentB, parentA
    }

    s.parents[parentB] = parentA
    s.sizes[parentA] += s.sizes[parentB]
    s.history = append(s.history, parentB)

    return true
}

func (s *solver) set(c coord, v byte) bool {
    s.lines[c.x][c.y] = v
    s.changes = append(s.changes, change{c, len(s.history)})

    w := len(s.lines[0])

    for k, t := range charToConnectionsTable[v] {
        if t == connect {
            n := coord{c.x + offsets[k].x, c.y + offsets[k].y}
    
            if s.lines[n.x][n.y] != '.' && !s.union(c.x * w + c.y, n.x * w + n.y) {
                return false
            }
        }
    }
    
    return true
}

func (s *solver) undo(until int) {
    for i := len(s.changes) - 1; i >= until; i-- {
        change := s.changes[i]
    
        for len(s.history) > change.resetPoint {
            node := s.history[len(s.history)-1]
            s.history = s.history[:len(s.history)-1]

            nodeParent := s.parents[node]

            s.sizes[nodeParent] -= s.sizes[node]
            s.parents[node] = node
        }

        s.lines[change.c.x][change.c.y] = '.'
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
        } else if char := s.lines[x][y]; char != '.' {
            i += int(charToConnectionsTable[char][(k + 2) % 4]) * powersOf3[k]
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

func getEntrypoint(char byte) int {
    for i, t := range charToConnectionsTable[char] {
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
