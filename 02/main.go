package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

const WAYPOINTS string = "roygbv"

/**
	Procházíme program (input), dokud nejsme na konci a počítáme počet kroků, které musíme udělat než se dostaneme na konec programu.
	'roygbv' se pořád opakuje, dokud nejsme na konci programu.
*/

func PartOne(inputFileName string) int {
	file, fileErr := os.Open(inputFileName)
	if fileErr != nil {
		panic(fileErr)
	}
	defer file.Close()

	stepsTaken := 1
	reader := bufio.NewReader(file)
	instruction, _, err := reader.ReadRune()
	for {
		if string(instruction) == string(WAYPOINTS[stepsTaken % len(WAYPOINTS)]) {
			instruction, _, err = reader.ReadRune();
		}
		if errors.Is(err, io.EOF) {
			break 										
		}
		stepsTaken++
	}
	return stepsTaken
}

func PartTwo(inputFileName string) int {

	file, fileErr := os.Open(inputFileName)
	if fileErr != nil {
		panic(fileErr)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		length := len(scanner.Text())
		return 6 * length - 5
	}
	return 0
}

func main() {
	filePath := "./input.txt"
	partOneResult := PartOne(filePath)
	partTwoResult := PartTwo(filePath)
	fmt.Println("============ Day 02 ============")
	fmt.Println("Part one solution: ", partOneResult)
	fmt.Println("Part two solution: ", partTwoResult)
}