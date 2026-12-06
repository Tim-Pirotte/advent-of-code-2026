package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	lights := parseLights("input.txt")

    visited := map[int]bool{}
    frontier := findCorners(lights, visited)
    nextFrontier := []int{}

    for {
        for _, light := range frontier {
            for neighbour := range lights[light] {
                if _, ok := visited[neighbour]; !ok {
                    visited[neighbour] = true
                    nextFrontier = append(nextFrontier, neighbour)
                }
            }
        }

        if len(nextFrontier) == 1 {
            fmt.Println(nextFrontier[0])

            return
        }

        if len(nextFrontier) == 0 {
            panic("Nothing in the frontier")
        }

        frontier, nextFrontier = nextFrontier, frontier[:0]
    }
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

func findCorners(lights map[int]map[int]bool, visited map[int]bool) []int {
    frontier := []int{}

    for light, neighbours := range lights {
        if len(neighbours) == 2 {
            frontier = append(frontier, light)
            visited[light] = true
        }
    }

    return frontier
}
