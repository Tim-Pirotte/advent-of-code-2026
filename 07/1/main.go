package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type position struct {
	x int
	y int
}

type point interface {
	getPosition(map[string]point) position
}

type knownPoint struct {
	position position
}

func (k *knownPoint) getPosition(map[string]point) position {
	return k.position
}

type relativePoint struct {
	relativeFrom     string
	relativePosition position
}

func (r *relativePoint) getPosition(points map[string]point) position {
	parentPosition := points[r.relativeFrom].getPosition(points)

	return position{
		parentPosition.x + r.relativePosition.x,
		parentPosition.y + r.relativePosition.y,
	}
}

type betweenPoint struct {
	left  string
	right string
}

func (b *betweenPoint) getPosition(points map[string]point) position {
	leftPosition := points[b.left].getPosition(points)
	rightPosition := points[b.right].getPosition(points)

	return position{(leftPosition.x + rightPosition.x) / 2, (leftPosition.y + rightPosition.y) / 2}
}

func main() {
	points := parsePoints("input.txt")
    fmt.Println(points["SHOVEL"].getPosition(points))
}

func parsePoints(path string) map[string]point {
	file, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	points := map[string]point{}

	for scanner.Scan() {
		line := scanner.Text()
        i := strings.IndexByte(line, ' ')
        name := line[:i]

        var p point

        switch line[i + len(" is ")] {
        case 'a':
            start := i + len(" is at ")
            comma := strings.IndexByte(line, ',')

            x, err := strconv.Atoi(line[start:comma])

            if err != nil {
                panic(err)
            }

            y, err := strconv.Atoi(line[comma + 1:])

            if err != nil {
                panic(err)
            }

            p = &knownPoint{position{x, y}}
        case 'b':
            start := i + len(" is between ")
            space := start + strings.IndexByte(line[start:], ' ')

            left := line[start:space]
            right := line[space + len("and ") + 1:]

            p = &betweenPoint{left, right}
        default:
            start := i + len(" is ")
            comma := strings.IndexByte(line, ',')
            space := comma + strings.IndexByte(line[comma:], ' ')

            x, err := strconv.Atoi(line[start:comma])

            if err != nil {
                panic(err)
            }

            y, err := strconv.Atoi(line[comma + 1:space])

            if err != nil {
                panic(err)
            }

            p = &relativePoint{line[space + len("from ") + 1:], position{x, y}}
        }

        points[name] = p
	}

    if err := scanner.Err(); err != nil {
		panic(err)
	}

    return points
}
