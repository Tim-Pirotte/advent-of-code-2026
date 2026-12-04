package main

import (
    "os"
    "testing"
)

var result int

func BenchmarkBranched(b *testing.B) {
    data, err := os.ReadFile("../input.txt")
    
    if err != nil {
        b.Fatal(err)
    }

    for b.Loop() {
        result = implementationBranched(data)
    }
}

func BenchmarkMod(b *testing.B) {
    data, err := os.ReadFile("../input.txt")

    if err != nil {
        b.Fatal(err)
    }

    for b.Loop() {
        result = implementationMod(data)
    }
}

func BenchmarkUnsafe(b *testing.B) {
    data, err := os.ReadFile("../input.txt")
    
    if err != nil {
        b.Fatal(err)
    }

    for b.Loop() {
        result = implementationUnsafe(data)
    }
}

func BenchmarkInt(b *testing.B) {
    data, err := os.ReadFile("../input.txt")
    
    if err != nil {
        b.Fatal(err)
    }

    for b.Loop() {
        result = implementationInt(data)
    }
}
