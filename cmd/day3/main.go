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
	banks := strings.Split(input, "\r\n")

	DoPartOne(banks)
	DoPartTwo(banks)
}

func DoPartOne(banks []string) {
	var total int64
	for _, bank := range banks {
		batteries := strings.Split(bank, "")
		var maxJoltage = "00"
		for index, battery1 := range batteries {
			if battery1 < strings.Split(maxJoltage, "")[0] {
				continue
			}
			for i := index + 1; i < len(batteries); i++ {
				temp := fmt.Sprintf("%s%s", battery1, batteries[i])
				if temp > maxJoltage {
					maxJoltage = temp
				}
			}
		}
		maxJoltageInt, _ := strconv.ParseInt(maxJoltage, 10, 64)
		total += maxJoltageInt
	}
	fmt.Println(total)
}

func DoPartTwo(banks []string) {
	var total int64
	for _, bank := range banks {
		var maxJoltage string
		var pointer int
		for len(maxJoltage) != 12 {
			for i := 9; i > 0; i-- {
				index := strings.Index(bank[pointer:], fmt.Sprintf("%d", i))
				if index == -1 {
					continue
				}
				if index <= len(bank[pointer:])-(12-len(maxJoltage)) {
					maxJoltage += strings.Split(bank[pointer:], "")[index]
					pointer += index + 1
					break
				}
			}
		}
		maxJoltageInt, _ := strconv.ParseInt(maxJoltage, 10, 64)
		total += maxJoltageInt
	}
	fmt.Println(total)
}
