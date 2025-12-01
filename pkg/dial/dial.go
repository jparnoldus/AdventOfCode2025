package dial

const DefaultPointer = 50
const DefaultMaxPointer = 99

type Dial struct {
	pointer    int
	maxPointer uint
	listeners  []chan int
}

func NewDial() *Dial {
	return &Dial{
		maxPointer: DefaultMaxPointer,
		pointer:    DefaultPointer,
	}
}

func (d *Dial) Turn(instruction *Instruction) {
	var click func()
	switch instruction.Direction {
	case DirectionLeft:
		click = d.clickLeft
	case DirectionRight:
		click = d.clickRight
	}

	for i := 0; i < int(instruction.Amount); i++ {
		click()
		if d.pointer == 0 {
			for _, listener := range d.listeners {
				listener <- 0
			}
		}
	}
}

func (d *Dial) clickLeft() {
	d.pointer--
	if d.pointer == 0-1 {
		d.pointer = DefaultMaxPointer
	}
}

func (d *Dial) clickRight() {
	d.pointer++
	if d.pointer == DefaultMaxPointer+1 {
		d.pointer = 0
	}
}

func (d *Dial) Current() uint64 {
	return uint64(d.pointer)
}

func (d *Dial) ListenToZeroClicks(zeroes chan int) {
	d.listeners = append(d.listeners, zeroes)
}
