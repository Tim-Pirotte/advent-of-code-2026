package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
    "container/heap"
)

const (
    elementCount = 3
)

type frequency struct {
    number int
    count int
}

type frequencyHeap []frequency

func (f frequencyHeap) Len() int           { return len(f) }
func (f frequencyHeap) Less(i, j int) bool { return f[i].count < f[j].count }
func (f frequencyHeap) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }

func (f *frequencyHeap) Push(x any) {
	*f = append(*f, x.(frequency))
}

func (f *frequencyHeap) Pop() any {
	old := *f
	n := len(old)
	x := old[n-1]
	*f = old[0 : n-1]

	return x
}

func main() {
    file, err := os.Open("input.txt")

    if err != nil {
        panic(err)
    }
    
    defer file.Close()

    scanner := bufio.NewScanner(file)

    frequencies := map[int]int{}

    for scanner.Scan() {
        n, err := strconv.Atoi(scanner.Text())
    
        if err != nil {
            panic(err)
        }

        frequencies[n]++
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }

    f := frequencyHeap(make([]frequency, len(frequencies)))
    i := 0

    for k, v := range frequencies {
        f[i] = frequency{k, v}
        i++
    }

    heap.Init(&f)

    result := 1

    for range elementCount {
        result *= f[0].number
        heap.Pop(&f)
    }

    fmt.Println(result)
}
