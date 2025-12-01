package dial

import (
	"fmt"
	"strconv"
)

type Direction rune

const (
	DirectionLeft  Direction = 'L'
	DirectionRight Direction = 'R'
)

type Instruction struct {
	Direction Direction
	Amount    uint64
}

func ParseInstruction(input string) (*Instruction, error) {
	amount, err := strconv.ParseUint(input[1:], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("could not parse amount: %w", err)
	}

	return &Instruction{
		Direction: Direction(input[0]),
		Amount:    amount,
	}, nil
}
