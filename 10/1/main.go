package main

import (
	"bufio"
	"fmt"
	"os"
)

var offsets = [...]coord{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

type tileType uint8

const (
	path tileType = iota
	wall
    robot
	shelter
)

type coord struct {
	x int
	y int
}

type level struct {
	robots []coord
	world  world
}

type world struct {
    grid   []tileType
    width  int
    height int
}

type frontierNode struct {
    pos  coord
    step int
}

func main() {
	levels := parseLevels("input.txt")
    instructionCounts := []int{}

    for _, level := range levels {
        instructionCount := 0

        for _, robot := range level.robots {
            instructionCount += floodFill(level.world, robot)
        }

        instructionCounts = append(instructionCounts, instructionCount)    
    }

    fmt.Println(getProduct(instructionCounts))
}

func parseLevels(filePath string) []level {
    file, err := os.Open(filePath)

    if err != nil {
        panic(err)
    }

    defer file.Close()

    scanner := bufio.NewScanner(file)

    levels := []level{}

    width := 0
    height := 0
    robots := []coord{}
    grid := []tileType{}

    for scanner.Scan() {
        line := scanner.Text()
    
        if line == "" {
            levels = append(levels, level{robots, world{grid, width, height}})

            width = 0
            height = 0
            robots = []coord{}
            grid = []tileType{}
        } else {
            if width == 0 {
                width = len(line)
            }

            for i, tile := range []byte(line) {
                var tileToAdd tileType

                switch tile {
                case '#':
                    tileToAdd = wall
                case '@':
                    tileToAdd = robot
                    robots = append(robots, coord{i, height})
                case 'S':
                    tileToAdd = shelter
                case '.':
                    tileToAdd = path
                default:
                    panic("unreachable")
                }

                grid = append(grid, tileToAdd)
            }

            height++
        }
    }

    if width != 0 {
        levels = append(levels, level{robots, world{grid, width, height}})
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }

    return levels
}

func floodFill(world world, robot coord) int {
    frontier := []frontierNode{{robot, 0}}
    visited := make([]bool, len(world.grid))
    visited[world.width * robot.y + robot.x] = true

    for len(frontier) > 0 {
        node := frontier[0]
        frontier = frontier[1:]

        for _, offset := range offsets {
            x := node.pos.x + offset.x
            y := node.pos.y + offset.y

            if 0 <= x && x < world.width && 0 <= y && y < world.height {
                if !visited[world.width * y + x] {
                    switch world.grid[world.width * y + x] {
                    case shelter:
                        return node.step + 1
                    case path:
                        frontier = append(frontier, frontierNode{coord{x, y}, node.step + 1})
                        visited[world.width * y + x] = true
                    }
                }
            }
        }
    }

    panic("no path to the shelter")
}

func aStar() int {
    return 0
}

func getProduct(a []int) int {
    if len(a) == 0 {
        return 0
    }

    product := 1

    for _, n := range a {
        product *= n
    }

    return product
}
