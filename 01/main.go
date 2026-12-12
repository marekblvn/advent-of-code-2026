package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func InitializeFrequencyMap(inputFileName string) (map[int64]int, error) {
	frequencyMap := make(map[int64]int)
	file, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		num, _ := strconv.ParseInt(scanner.Text(), 10, 64)
		frequencyMap[num]++
	}

	if scanner.Err() != nil {
		err = scanner.Err()
	}
	return frequencyMap, err
}

func PartTwo(inputFileName string) int64 {
	freqMap, err := InitializeFrequencyMap(inputFileName)

	if err != nil {
		panic(err)
	}

	keys := make([]int64, 0, len(freqMap))
	for key := range freqMap {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if freqMap[a] != freqMap[b] {
			return freqMap[a] < freqMap[b]
		}
		return a > b
	})

	topThree := keys[:3]
	product := int64(1)
	for _, key := range topThree {
		product *= key
	}

	return product
}

func PartOne(inputFileName string) int64 {
	freqMap, err := InitializeFrequencyMap(inputFileName)

	if err != nil {
		panic(err)
	}

	keys := make([]int64, 0, len(freqMap))
	for key := range freqMap {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if freqMap[a] != freqMap[b] {
			return freqMap[a] > freqMap[b]
		}
		return a < b
	})

	topThree := keys[:3]
	product := int64(1)
	for _, key := range topThree {
		product *= key
	}

	return product
}

func main() {
	partOneResult := PartOne("./test.txt")
	partTwoResult := PartTwo("./test.txt")
	fmt.Println("============ Day 01 ============")
	fmt.Println("Part one solution: ", partOneResult)
	fmt.Println("Part two solution: ", partTwoResult)
}