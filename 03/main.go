package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct { X, Y int }

func LoadPoints(inputFilePath string) map[Point]bool {
	file, fileErr := os.Open(inputFilePath)
	if fileErr != nil {
		panic(fileErr)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	points := map[Point]bool{}
	row := 0
	for scanner.Scan() {
		line := scanner.Text()
		for column := 0; column < len(line); column++ {
			charByte := line[column] // 35 = # 		46 = .
			if charByte == 35 {
				points[Point{row, column}] = true
			}
		}
		row++
	}
	return points
}

func PartOne(inputFilePath string) int {
	points := LoadPoints(inputFilePath)
	rows := map[int][]int{}
	columns := map[int][]int{}

	count := 0

	for p := range points {
		rows[p.Y] = append(rows[p.Y], p.X)
		columns[p.X] = append(columns[p.X], p.Y)
	}

	for p := range points {
		x, y := p.X, p.Y
		line, start := rows[y], x
		if len(columns[x]) < len(rows[y]) {
			line, start = columns[x], y
		}

		for _, v := range line {
			d := v - start
			if d > 0 && points[Point{x + d, y}] && points[Point{x, y + d}] && points[Point{x + d, y + d}] {
				count++
			}
		}
	}
	return count
}

func PartTwo(inputFilePath string) int {
	points := LoadPoints(inputFilePath)

	count := 0

	for a := range points {
		for b := range points {
			dx, dy := b.X - a.X, b.Y - a.Y

			if dx <= 0 || dy < 0 {
				continue
			}

			if points[Point{a.X - dy, a.Y + dx}] && points[Point{b.X - dy, b.Y + dx}] {
				count++
			}
		}
	}

	return count
}

func main() {
	filePath := "./input.txt"
	partOneResult := PartOne(filePath)
	partTwoResult := PartTwo(filePath)
	fmt.Println("============ Day 03 ============")
	fmt.Println("Part one solution: ", partOneResult)
	fmt.Println("Part two solution: ", partTwoResult)
}