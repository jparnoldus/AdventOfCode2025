package main

import (
	"AdventOfCode2025/pkg/dial"
	"fmt"
	"io"
	"log"
	"os"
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

	doPartOne(lines)
	doPartTwo(lines)
}

func doPartOne(lines []string) {
	var instructions []*dial.Instruction
	for _, line := range lines {
		instruction, err := dial.ParseInstruction(line)
		if err != nil {
			log.Fatalf("Could not parse instruction %v: %w", line, err)
		}
		instructions = append(instructions, instruction)
	}

	d := dial.NewDial()

	var amountOfZeroes int
	for _, instruction := range instructions {
		d.Turn(instruction)

		if d.Current() == 0 {
			amountOfZeroes++
		}
	}
	fmt.Println(amountOfZeroes)
}

func doPartTwo(lines []string) {
	var instructions []*dial.Instruction
	for _, line := range lines {
		instruction, err := dial.ParseInstruction(line)
		if err != nil {
			log.Fatalf("Could not parse instruction %v: %w", line, err)
		}
		instructions = append(instructions, instruction)
	}

	d := dial.NewDial()

	listenToZeroes := make(chan int)
	d.ListenToZeroClicks(listenToZeroes)

	var clickedPastZero int
	go func() {
		for range listenToZeroes {
			clickedPastZero++
		}
	}()

	for _, instruction := range instructions {
		d.Turn(instruction)
	}
	close(listenToZeroes)

	fmt.Println(clickedPastZero)
}
