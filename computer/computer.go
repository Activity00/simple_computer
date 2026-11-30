package computer

import (
	"fmt"
	"simple_computer/bus"
	"simple_computer/cpu"
	"simple_computer/io"
	"simple_computer/memory"
)

const DefaultMaxSteps = 256

type Computer struct {
	Bus      *bus.Bus
	CPU      *cpu.CPU
	Memory   *memory.Memory64K
	Display  *io.DisplayAdapter
	Keyboard *io.KeyboardAdapter

	screenChannel chan *[160][240]byte
	quitChannel   chan bool
}

type RunResult struct {
	Output    string
	Steps     uint64
	Transfers uint64
	Registers cpu.Registers
}

func NewComputer(screenChannel chan *[160][240]byte, quitChannel chan bool) *Computer {
	systemBus := bus.NewBus(16)
	ram := memory.NewMemory64K(systemBus)
	display := io.NewDisplayAdapter()
	keyboard := io.NewKeyboardAdapter()
	_ = systemBus.MapDevice(io.KeyboardAddress, io.KeyboardAddress, keyboard)
	_ = systemBus.MapDevice(io.DisplayAddress, io.DisplayAddress, display)
	machine := &Computer{
		Bus:           systemBus,
		CPU:           cpu.NewCPU(systemBus, ram),
		Memory:        ram,
		Display:       display,
		Keyboard:      keyboard,
		screenChannel: screenChannel,
		quitChannel:   quitChannel,
	}
	io.NewScreenControl(display, screenChannel, quitChannel)
	return machine
}

func DemoProgram() []uint16 {
	message := "HELLO, COMPUTER!\n"
	program := make([]uint16, 0, len(message)*2+1)
	for _, character := range []byte(message) {
		program = append(program, cpu.Encode(cpu.LDI, uint16(character)))
		program = append(program, cpu.Encode(cpu.OUT, io.DisplayAddress))
	}
	program = append(program, cpu.Encode(cpu.HLT, 0))
	return program
}

func (c *Computer) PowerUp() RunResult {
	result, err := c.Run(DemoProgram(), DefaultMaxSteps)
	if err != nil {
		panic(err)
	}
	return result
}

func (c *Computer) Run(program []uint16, maxSteps uint64) (RunResult, error) {
	if err := c.Memory.Load(0, program); err != nil {
		return RunResult{}, err
	}
	startTransfers := c.Bus.TransferCount()
	c.Display.Reset()
	c.CPU.Reset()
	if err := c.CPU.Run(maxSteps); err != nil {
		return RunResult{}, fmt.Errorf("run computer: %w", err)
	}
	return RunResult{Output: c.Display.Text(), Steps: c.CPU.Steps(), Transfers: c.Bus.TransferCount() - startTransfers, Registers: c.CPU.Registers()}, nil
}
