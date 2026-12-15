package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math"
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
	robots   []coord
    shelters []coord
	world    world
}

type world struct {
    grid   []tileType
    width  int
    height int
}

type floodFillNode struct {
    pos  coord
    step int
}

type aStarNode struct {
    pos  coord
    step int
    cost int
}

type costHeap []aStarNode

func (c costHeap) Len() int {
    return len(c)
}

func (c costHeap) Less(i, j int) bool {
    return c[i].cost < c[j].cost
}

func (c costHeap) Swap(i, j int) {
    c[i], c[j] = c[j], c[i]
}

func (c *costHeap) Push(x any) {
    *c = append(*c, x.(aStarNode))
}

func (c *costHeap) Pop() any {
    element := (*c)[len(*c) - 1]
    *c = (*c)[:len(*c) - 1]

    return element
}

func main() {
	levels := parseLevels("input.txt")
    instructionCounts := []int{}

    for _, level := range levels {
        instructionCount := 0

        for i, robot := range level.robots {
            instructionCount += aStar(level.world, robot, level.shelters[i])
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
    shelters := []coord{}
    grid := []tileType{}

    for scanner.Scan() {
        line := scanner.Text()
    
        if line == "" {
            levels = append(levels, level{robots, shelters, world{grid, width, height}})

            width = 0
            height = 0
            robots = []coord{}
            shelters = []coord{}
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
                    shelters = append(shelters, coord{i, height})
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
        levels = append(levels, level{robots, shelters, world{grid, width, height}})
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }

    return levels
}

func floodFill(world world, robot coord) int {
    frontier := []floodFillNode{{robot, 0}}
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
                        // We can return immediatly
                        return node.step + 1
                    case path:
                        frontier = append(frontier, floodFillNode{coord{x, y}, node.step + 1})
                        // We may do this here
                        visited[world.width * y + x] = true
                    }
                }
            }
        }
    }

    panic("no path to the shelter")
}

func aStar(world world, robot coord, shelterPos coord) int {
    frontier := costHeap{{robot, 0, heuristic(robot, shelterPos)}}
    // Useless for one element
    heap.Init(&frontier)

    best := make([]int, len(world.grid))

    for i := range best { 
        best[i] = math.MaxInt 
    }

    best[world.width * robot.y + robot.x] = 0

    for len(frontier) > 0 {
        node := heap.Pop(&frontier).(aStarNode)

        if node.pos == shelterPos {
            return node.step
        }

        if node.step <= best[world.width * node.pos.y + node.pos.x] {
            for _, offset := range offsets {
                x := node.pos.x + offset.x
                y := node.pos.y + offset.y
                step := node.step + 1

                if 0 <= x && x < world.width && 0 <= y && y < world.height {
                    if world.grid[world.width * y + x] != wall && step < best[world.width * y + x] {
                        pos := coord{x, y}

                        heap.Push(
                            &frontier,
                            aStarNode{
                                pos, 
                                step, 
                                step + heuristic(pos, shelterPos),
                            }, 
                        )

                        best[world.width * y + x] = step
                    }
                }
            }
        }
    }

    panic("no path to the shelter")
}

func heuristic(pos coord, shelter coord) int {
    return abs(pos.x - shelter.x) + abs(pos.y - shelter.y)
}

func abs(a int) int {
    if a < 0 {
        return -a
    }

    return a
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
