//go:build !solution

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: wordcount <file1> <file2> ...")
		os.Exit(1)
	}
	counts := make(map[string]int64)
	for _, filename := range os.Args[1:] {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Printf("Error opening file %s: %v\n", filename, err)
			continue
		}
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			counts[line]++
		}
		if err := scanner.Err(); err != nil {
			fmt.Printf("Error reading file %s: %v\n", filename, err)
		}
	}
	for line, count := range counts {
		if count >= 2 {
			fmt.Printf("%d\t%s\n", count, line)
		}
	}
}
