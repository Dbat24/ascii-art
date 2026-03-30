package main

import (
	
	"fmt"
	"os"
	"strings"
)

func splitInput(text string) []string {
	texts := strings.Split(text, "\\n")
	return texts
}

func loadBanner(filename string) []string {
	texts, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error: Error reading file", err)
		return nil
	}
	result := strings.Split(string(texts), "\n")
	return result
}

func printArt(lines []string, banner []string) {
	for _, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		}
		for row := 0; row < 9; row++ {
		for _, ch := range line {
		ascii := int(ch)
		fmt.Print (banner [(ascii - 32) * 9 + row])

		}
		fmt.Println()
		}
	}
}

func main(){
	// Validate The os.Args input
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run .[string]")
		os.Exit(1)
	}

	// Get Input
	input := os.Args[1]
	
	//SplitInput
	lines := splitInput(input)

	//loadBanner
	banner := loadBanner("shadow.txt")

	//printArt
	printArt(lines, banner)

}

