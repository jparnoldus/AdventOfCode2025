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
	lines := strings.Split(input, "\r\n")

	var ranges []Range
	var ingredients []int64
	for _, line := range lines {
		if strings.Contains(line, "-") {
			parts := strings.Split(line, "-")
			start, _ := strconv.ParseInt(parts[0], 10, 64)
			end, _ := strconv.ParseInt(parts[1], 10, 64)
			ranges = append(ranges, Range{
				Start: start,
				End:   end,
			})
		} else if line == "" {
			continue
		} else {
			id, _ := strconv.ParseInt(line, 10, 64)
			ingredients = append(ingredients, id)
		}
	}

	DoPartOne(ranges, ingredients)
	DoPartTwo(ranges)
}

func DoPartOne(ranges []Range, ingredients []int64) {
	var freshCount int
	for _, ingredient := range ingredients {
		certifiedFresh := false
		for _, r := range ranges {
			if ingredient >= r.Start && ingredient <= r.End {
				certifiedFresh = true
				break
			}
		}
		if certifiedFresh {
			freshCount++
		}
	}
	fmt.Println(freshCount)
}

type Range struct {
	Start int64
	End   int64
}

func DoPartTwo(ranges []Range) {
	var freshRanges []*Range
	for {
		var altered bool
		for _, r := range ranges {
			if len(freshRanges) == 0 {
				freshRanges = append(freshRanges, &r)
				continue
			}

			var matched bool
			for _, freshRange := range freshRanges {
				if (r.Start <= freshRange.Start && r.End >= freshRange.End) || // r f f r
					(r.Start <= freshRange.Start && r.End <= freshRange.End && r.End >= freshRange.Start) || // r f r f
					(r.Start >= freshRange.Start && r.Start <= freshRange.End && r.End >= freshRange.End) || // f r f r
					(r.Start >= freshRange.Start && r.Start <= freshRange.End && r.End >= freshRange.Start && r.End <= freshRange.End) { // f r r f
					freshRange.Start = min(r.Start, freshRange.Start)
					freshRange.End = max(r.End, freshRange.End)
					matched = true
					altered = true
					break
				}
			}
			if !matched {
				freshRanges = append(freshRanges, &r)
			}
		}
		if !altered {
			break
		}
		// Do a little dance
		ranges = []Range{}
		for _, freshRange := range freshRanges {
			ranges = append(ranges, *freshRange)
		}
		freshRanges = []*Range{}
	}

	var total int64
	for _, freshRange := range freshRanges {
		total += freshRange.End - freshRange.Start + 1 // Add one because exclusive
	}
	fmt.Println(total)
}
