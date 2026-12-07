package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type position struct {
	x float64
	y float64
}

type equation struct {
    coefficients []float64
    constant     position
}

func main() {
	equations, xIndex, coefficientsCount := parseEquations("input.txt")
    pivotRows := make([]int, coefficientsCount)

    for i := range pivotRows {
        pivotRows[i] = -1
    }

    row := 0

    for column := 0; column < coefficientsCount && row < len(equations); column++ {
        largestRow := -1
        largestValue := -1.0

        for i := row; i < len(equations); i++ {
            if column < len(equations[i].coefficients) {
                absoluteValue := math.Abs(float64(equations[i].coefficients[column]))

                if absoluteValue > largestValue {
                    largestRow = i
                    largestValue = absoluteValue
                }
            } else {
                panic("will this be triggered?")
            }
        }

        if largestValue > 1e-9 {
            equations[row], equations[largestRow] = equations[largestRow], equations[row]

            pivot := equations[row].coefficients[column]

            for i := column; i < coefficientsCount; i++ {
                equations[row].coefficients[i] /= pivot
            }

            equations[row].constant.x /= pivot
            equations[row].constant.y /= pivot

            for i := range equations {
                if i != row {
                    if factor := equations[i].coefficients[column]; factor != 0 {
                        for j := column; j < coefficientsCount; j++ {
                            equations[i].coefficients[j] -= factor * equations[row].coefficients[j]
                        }

                        equations[i].constant.x -= factor * equations[row].constant.x
                        equations[i].constant.y -= factor * equations[row].constant.y
                    }
                }
            }

            pivotRows[column] = row
            row++
        }
    }

    rowWithX := pivotRows[xIndex]
    fmt.Println(equations[rowWithX].constant.x, equations[rowWithX].constant.y)
}

func parseEquations(path string) ([]equation, int, int) {
	file, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	pointsIndices := map[string]int{}
    equations := []equation{}

	for scanner.Scan() {
		line := scanner.Text()
        i := strings.IndexByte(line, ' ')
        name := line[:i]

        index := getIndex(pointsIndices, name)

        var e equation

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

            e = equation{make([]float64, index + 1), position{float64(x), float64(y)}}
            e.coefficients[index] = 1
        case 'b':
            start := i + len(" is between ")
            space := start + strings.IndexByte(line[start:], ' ')

            left := line[start:space]
            right := line[space + len("and ") + 1:]

            indexLeft := getIndex(pointsIndices, left)
            indexRight := getIndex(pointsIndices, right)

            e = equation{make([]float64, max(index, indexLeft, indexRight) + 1), position{0, 0}}
            e.coefficients[index] = 2
            e.coefficients[indexLeft]--
            e.coefficients[indexRight]--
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

            relativeTo := line[space + len("from ") + 1:]

            indexRelativeTo := getIndex(pointsIndices, relativeTo)

            e = equation{
                make([]float64, max(index, indexRelativeTo) + 1), position{float64(x), float64(y)},
            }

            e.coefficients[index] = 1
            e.coefficients[indexRelativeTo]--
        }

        equations = append(equations, e)
	}

    if err := scanner.Err(); err != nil {
		panic(err)
	}

    coefficientsCount := len(pointsIndices)

    for i := range equations {
        padded := make([]float64, coefficientsCount)
        copy(padded, equations[i].coefficients)
        equations[i].coefficients = padded
    }

    return equations, getIndex(pointsIndices, "X"), coefficientsCount
}

func getIndex(pointsIndices map[string]int, name string) int {
    if index, ok := pointsIndices[name]; ok {
        return index
    } else {
        index = len(pointsIndices)
        pointsIndices[name] = index

        return index
    }
}
