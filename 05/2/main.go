package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type instruction interface {
    eval(int) int
}

type add struct {
    value int
}

func (a add) eval(current int) int {
    return current * 10 + a.value
}

type mul struct {
    value int
}

func (m mul) eval(current int) int {
    return current * m.value
}

type div struct {
    value int
}

func (d div) eval(current int) int {
    return current / d.value
}

type transform struct {
    from byte
    to   byte
}

func (t transform) eval(current int) int {
    text := []byte(strconv.Itoa(current))

    for i, c := range text {
        if c == t.from {
            text[i] = byte(t.to)
        }
    }

    result, err := strconv.Atoi(string(text))

    if err != nil {
        panic(err)
    }

    return result
}

type octal struct{}

func (o octal) eval(current int) int {
    result, err := strconv.Atoi(strconv.FormatInt(int64(current), 8))
    
    if err != nil {
        panic(err)
    }

    return int(result)
}

type bksp struct{}

func (b bksp) eval(current int) int {
    return current / 10
}

func main() {
    data, err := os.ReadFile("input.txt")
    
    if err != nil {
        panic(err)
    }

    text := string(data)
    instructions := []instruction{}
    i := 0

    for {
        next := strings.IndexByte(text[i:], '[')

        if next == -1 {
            break
        }

        i += next + 1

        var instruction instruction

        switch text[i] {
        case '*':
            instruction = mul{int(text[i + 1]) - 48}
        case '/':
            instruction = div{int(text[i + 1]) - 48}
        case 'o':
            instruction = octal{}
        case 'b':
            instruction = bksp{}
        default:
            switch text[i + 1] {
            case '-':
                instruction = transform{text[i], text[i + 3]}
            default:
                instruction = add{int(text[i]) - 48}
            }
        }

        instructions = append(instructions, instruction)
    }

    numbers := map[int]bool{}
    tryCombinations(0, instructions, numbers)

	result := 0

	for n := range numbers {
		result += n
	}

	fmt.Println(result)
}

func tryCombinations(value int, instructions []instruction, numbers map[int]bool) {
    for _, instruction := range instructions {
        result := instruction.eval(value)

        if result < 10_000 {
            if _, ok := numbers[result]; !ok {
                numbers[result] = true
                tryCombinations(result, instructions, numbers)
            }
        }
    }
}
