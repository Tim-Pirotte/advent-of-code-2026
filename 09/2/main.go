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

type island struct {
    start coord
    min   coord
    max   coord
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

    ok := repairCircuitBoard(lines)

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

func repairCircuitBoard(lines [][]byte) bool {
    changed := true

    for changed {
        changed = false

        for i := range lines {
            for j := range len(lines[0]) {
                if lines[i][j] == '.' {
                    values := getPossibleCellValues(lines, coord{i, j})

                    if len(values) == 0 {
                        return false
                    }

                    if len(values) == 1 {
                        changed = true
                        lines[i][j] = values[0]
                    }
                }
            }
        }
    }

    validIslands := map[island][][]byte{}
    islands := getIslands(lines)

    for _, island := range islands {
        islandLines := getIslandLines(lines, island)
        unknown, _ := getUnknownCell(islandLines)
        values := getPossibleCellValues(islandLines, unknown)
        // blockages := countBlockages(islandLines)
        valid := false

        for i, value := range values {
            islandLines[unknown.x][unknown.y] = value
            
            if ok := repairCircuitBoard(islandLines); ok { // && !hasCycles(islandLines, blockages) {
                validIslands[island] = islandLines
                valid = true

                break
            }

            if i != len(values) - 1 {
                islandLines = getIslandLines(lines, island)
            }
        }

        if !valid {
            return false
        }
    }

    if len(islands) != len(validIslands) {
        return false
    }

    // If we parallelize this then we have to be carefull with overwriting overlapping islands
    for island, islandLines := range validIslands {
        minX := max(island.min.x - 1, 0)
        minY := max(island.min.y - 1, 0)

        for i := range islandLines { 
            copy(lines[minX + i][minY:minY + len(islandLines[i])], islandLines[i])
        }
    }

    return true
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

func getIslands(lines [][]byte) []island {
    islands := []island{}
    seen := make([][]bool, len(lines))

    for i := range seen {
        seen[i] = make([]bool, len(lines[0]))
    }

    for i, line := range lines {
        for j, cell := range line {
            if cell == '.' && !seen[i][j] {
                seen[i][j] = true
                startCoord := coord{i, j}
                stack := []coord{startCoord}
                minCoord := startCoord
                maxCoord := startCoord

                for len(stack) > 0 {
                    c := stack[len(stack) - 1]
                    stack = stack[:len(stack) - 1]
                
                    for _, offset := range offsets {
                        x := c.x + offset.x
                        y := c.y + offset.y

                        if 0 <= x && x < len(lines) && 0 <= y && y < len(line) {
                            if lines[x][y] == '.' && !seen[x][y] {
                                seen[x][y] = true
                                coord := coord{x, y}
                                stack = append(stack, coord)

                                minCoord.x = min(minCoord.x, coord.x)
                                minCoord.y = min(minCoord.y, coord.y)
                                maxCoord.x = max(maxCoord.x, coord.x)
                                maxCoord.y = max(maxCoord.y, coord.y)
                            }
                        }
                    }
                }

                islands = append(islands, island{startCoord, minCoord, maxCoord})
            }
        }
    }

    return islands
}

func getIslandLines(lines [][]byte, island island) [][]byte {
    minX := max(island.min.x-1, 0)
    minY := max(island.min.y-1, 0)
    maxX := min(island.max.x+1, len(lines) - 1)
    maxY := min(island.max.y+1, len(lines[0]) - 1)

    islandLines := make([][]byte, maxX - minX + 1)

    for i := range islandLines {
        islandLines[i] = make([]byte, maxY - minY + 1)
        copy(islandLines[i], lines[minX + i][minY:maxY + 1])
    }

    return islandLines
}

func getUnknownCell(lines [][]byte) (coord, bool) {
    for i, line := range lines {
        for j, char := range line {
            if char == '.' {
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
