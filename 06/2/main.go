package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type diagonalPoint struct {
    diagonal int
    index    int
}

type cartesianPoint struct {
    x int
    y int
}

func main() {
    targetLight := 2026

    pos1Real := cartesianPoint{47, 30}
    pos2Real := cartesianPoint{29, 59}
    pos3Real := cartesianPoint{56, 35}

    lights := parseLights("input.txt")

    corner := getCorner(lights)
    visited := map[int]bool{corner: true}
    frontier := []int{corner}

    diagonal := 0

    targetDiagonal := diagonalPoint{}

    pos1Diagonal := diagonalPoint{}
    pos2Diagonal := diagonalPoint{}
    pos3Diagonal := diagonalPoint{}

    for len(frontier) > 0 {
        nextFrontier := []int{}

        for i, light := range frontier {
            pos := diagonalPoint{diagonal, i}
            
            switch light {
            case targetLight:
                targetDiagonal = pos
            case 1:
                pos1Diagonal = pos
            case 2:
                pos2Diagonal = pos
            case 3:
                pos3Diagonal = pos
            }
        
            // First find the leftmost
            for neighbour := range lights[light] {
                if _, ok := visited[neighbour]; !ok && (i + 1 >= len(frontier) || !lights[frontier[i + 1]][neighbour]) {
                    nextFrontier = append(nextFrontier, neighbour)
                    visited[neighbour] = true
                    
                    break
                }
            }

            // The remaining one, if it exists, will now be added
            for neighbour := range lights[light] {
                if _, ok := visited[neighbour]; !ok {
                    visited[neighbour] = true
                    nextFrontier = append(nextFrontier, neighbour)

                    break
                }
            }
        }

        frontier = nextFrontier
        diagonal++
    }

    gridSize := int(math.Sqrt(float64(len(lights))))

    targetCartesian := diagonalToCartesian(targetDiagonal, gridSize)
    pos1Cartesian := diagonalToCartesian(pos1Diagonal, gridSize)
    pos2Cartesian := diagonalToCartesian(pos2Diagonal, gridSize)
    pos3Cartesian := diagonalToCartesian(pos3Diagonal, gridSize)

    for _, swap := range []bool{false, true} {
        for _, sx := range []int{-1, 1} {
            for _, sy := range []int{-1, 1} {
                p1 := transform(pos1Cartesian, swap, sx, sy)
                p2 := transform(pos2Cartesian, swap, sx, sy)
                p3 := transform(pos3Cartesian, swap, sx, sy)

                if p2.x - p1.x == pos2Real.x - pos1Real.x &&
                    p2.y - p1.y == pos2Real.y - pos1Real.y &&
                    p3.x - p1.x == pos3Real.x - pos1Real.x &&
                    p3.y - p1.y == pos3Real.y - pos1Real.y {

                    target := transform(targetCartesian, swap, sx, sy)
                    fmt.Println(pos1Real.x + target.x - p1.x, pos1Real.y + target.y - p1.y)

                    return
                }
            }
        }
    }

    panic("no valid transform")
}

func parseLights(path string) map[int]map[int]bool {
    file, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

    lights := map[int]map[int]bool{}

	for scanner.Scan() {
		line := scanner.Text()

        dashIndex := strings.IndexByte(line, '-')
        left, err := strconv.Atoi(line[:dashIndex])
	
        if err != nil {
            panic(err)
        }

        i := dashIndex + 1

        for i < len(line) {
            value := 0

            for ; i < len(line) && line[i] != ','; i++ {
                value = value * 10 + int(line[i]) - 48
            }

            i++

            if lights[left] == nil {
                lights[left] = map[int]bool{}
            }

            if lights[value] == nil {
                lights[value] = map[int]bool{}
            }

            lights[left][value] = true
            lights[value][left] = true
        }
    }

    if err := scanner.Err(); err != nil {
		panic(err)
	}

    return lights
}

func getCorner(lights map[int]map[int]bool) int {
    for light, neighbours := range lights {
        if len(neighbours) == 2 {
            return light
        }
    }

    panic("unreachable")
}

func diagonalToCartesian(p diagonalPoint, gridSize int) cartesianPoint {
    minX := max(0, p.diagonal - (gridSize - 1))
    x := minX + p.index

    return cartesianPoint{x, p.diagonal - x}
}

func transform(p cartesianPoint, swap bool, sx, sy int) cartesianPoint {
    x, y := p.x, p.y

    if swap {
        x, y = y, x
    }

    return cartesianPoint{x * sx, y * sy}
}
