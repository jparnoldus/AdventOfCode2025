package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Could not open input file")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}

	input := string(data)
	rangesStr := strings.Split(input, ",")

	var ranges []Range
	for _, s := range rangesStr {
		parts := strings.Split(s, "-")

		ranges = append(ranges, Range{
			First: parts[0],
			Last:  parts[1],
		})
	}

	doPartOne(ranges)
	doPartTwo(ranges)
}

func doPartOne(ranges []Range) {
	var invalidIds []int64
	for _, r := range ranges {
		invalidIds = append(invalidIds, r.GetInvalidIDs()...)
	}

	var result int64
	for _, id := range invalidIds {
		result += id
	}

	fmt.Println(result)
}

func doPartTwo(ranges []Range) {
	var invalidIds []int64
	for _, r := range ranges {
		invalidIds = append(invalidIds, r.GetEvenMoreInvalidIDs()...)
	}

	unique := make(map[int64]bool)
	for _, id := range invalidIds {
		unique[id] = true
	}

	var temp []int64
	for i := range unique {
		temp = append(temp, i)
	}

	var result int64
	for _, id := range temp {
		result += id
	}

	fmt.Println(result)
}

type Range struct {
	First string
	Last  string
}

func (r *Range) GetInvalidIDs() []int64 {
	var invalidIds []int64

	firstInt, _ := strconv.ParseInt(r.First, 10, 64)
	lastInt, _ := strconv.ParseInt(r.Last, 10, 64)

	var firstHalf string
	if len(r.First) == 1 {
		firstHalf = r.First
	} else if len(r.First)%2 == 0 {
		firstHalf = r.First[:len(r.First)/2]
	} else {
		firstHalf = r.First[:len(r.First)/2-1]
	}

	start, _ := strconv.ParseInt(firstHalf, 10, 64)

	var temp int64
	for temp < lastInt {
		temp, _ = strconv.ParseInt(fmt.Sprintf("%d%d", start, start), 10, 64)
		if temp >= firstInt && temp <= lastInt {
			invalidIds = append(invalidIds, temp)
		}
		start++
	}

	return invalidIds
}

func (r *Range) GetEvenMoreInvalidIDs() []int64 {
	var invalidIds []int64

	firstInt, _ := strconv.ParseInt(r.First, 10, 64)
	lastInt, _ := strconv.ParseInt(r.Last, 10, 64)

	currentStr := "1"
	current, _ := strconv.ParseInt(currentStr, 10, 64)

	var lastDouble int64
	for lastDouble < lastInt {
		for i := 2; i < len(r.Last)+1; i++ {
			var test string
			for j := 0; j < i; j++ {
				test += fmt.Sprintf("%d", current)
			}
			temp, _ := strconv.ParseInt(test, 10, 64)
			if i == 2 {
				lastDouble = temp
			}
			if temp >= firstInt && temp <= lastInt {
				invalidIds = append(invalidIds, temp)
			}
		}
		current++
		currentStr = fmt.Sprintf("%d", current)
	}

	unique := make(map[int64]bool)
	for _, id := range invalidIds {
		unique[id] = true
	}

	var temp []int64
	for i := range unique {
		temp = append(temp, i)
	}

	return temp
}
