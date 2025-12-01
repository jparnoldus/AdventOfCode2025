package dial

import "testing"

func TestDial_Turn(t *testing.T) {
	tests := []struct {
		input int
		Instruction
		output int
	}{
		{
			11,
			Instruction{
				Direction: DirectionRight,
				Amount:    8,
			},
			19,
		},
		{
			19,
			Instruction{
				Direction: DirectionLeft,
				Amount:    19,
			},
			0,
		},
		{
			99,
			Instruction{
				Direction: DirectionRight,
				Amount:    1,
			},
			0,
		},
		{
			0,
			Instruction{
				Direction: DirectionLeft,
				Amount:    1,
			},
			99,
		},
		{
			5,
			Instruction{
				Direction: DirectionLeft,
				Amount:    10,
			},
			95,
		},
	}

	d := NewDial()
	for _, tt := range tests {
		d.pointer = tt.input

		d.Turn(&tt.Instruction)

		if d.pointer != tt.output {
			t.Fatalf("Pointer should be %d, is %d", tt.output, d.pointer)
		}
	}
}
