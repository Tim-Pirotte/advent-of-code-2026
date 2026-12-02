package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const (
    elementCount = 3
)

func main() {
    file, err := os.Open("input.txt")

    if err != nil {
        panic(err)
    }
    
    defer file.Close()

    scanner := bufio.NewScanner(file)

    frequencies := map[int]int{}
    mostFrequent := [elementCount]int{}
    mostFrequentIDs := [elementCount]int{}

    for scanner.Scan() {
        n, err := strconv.Atoi(scanner.Text())
    
        if err != nil {
            panic(err)
        }

        frequencies[n]++
        frequency := frequencies[n]

        i := 0
        j := 0

        for i < elementCount && frequency > mostFrequent[i] {
            if mostFrequentIDs[i] == n {
                j = i
            }
            
            i++
        }

        for ; j < i - 1; j++ {
            mostFrequent[j] = mostFrequent[j + 1]
            mostFrequentIDs[j] = mostFrequentIDs[j + 1]
        }

        if i != 0 {
            mostFrequent[i - 1] = frequency
            mostFrequentIDs[i - 1] = n
        }
    }

    if err := scanner.Err(); err != nil {
        panic(err)
    }

    result := 1

    for _, n := range mostFrequentIDs {
        result *= n
    }

    fmt.Println(result)
}
