package main

import (
	"fmt"
	"simple_computer/computer"
)

func main() {
	screenChannel := make(chan *[160][240]byte, 1)
	quitChannel := make(chan bool, 1)
	simpleComputer := computer.NewComputer(screenChannel, quitChannel)
	result := simpleComputer.PowerUp()
	fmt.Printf("output: %q\nsteps: %d\ntransfers: %d\nregisters: PC=0x%04X A=0x%04X Z=%t\n", result.Output, result.Steps, result.Transfers, result.Registers.PC, result.Registers.A, result.Registers.Z)
}
