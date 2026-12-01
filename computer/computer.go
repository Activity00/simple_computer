package computer

import (
	"context"
	"fmt"
	"simple_computer/bus"
	"simple_computer/cpu"
	"simple_computer/io"
	"simple_computer/memory"
	"time"
)

const DefaultMaxSteps = 256

type Computer struct {
	Bus      *bus.Bus
	CPU      *cpu.CPU
	Memory   *memory.Memory64K
	Display  *io.DisplayAdapter
	Keyboard *io.KeyboardAdapter
	Video    *io.FramebufferAdapter

	screenChannel chan *[160][240]byte
	quitChannel   chan bool
}

const (
	VisualWidth  = io.FramebufferWidth
	VisualHeight = io.FramebufferHeight
)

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

// NewVisualComputer adds a color framebuffer and a present register to the
// basic computer. The guest still reaches both through the system bus.
func NewVisualComputer(frames chan io.Frame) *Computer {
	machine := NewComputer(nil, nil)
	machine.Video = io.NewFramebufferAdapter(frames)
	videoControl := io.NewVideoControl(machine.Video)
	_ = machine.Bus.MapDevice(io.FramebufferBase, io.FramebufferBase+io.FramebufferSize-1, machine.Video)
	_ = machine.Bus.MapDevice(io.VideoPresentAddress, io.VideoPresentAddress, videoControl)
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
	if err := c.Load(program); err != nil {
		return RunResult{}, err
	}
	startTransfers := c.Bus.TransferCount()
	c.Display.Reset()
	if err := c.CPU.Run(maxSteps); err != nil {
		return RunResult{}, fmt.Errorf("run computer: %w", err)
	}
	return RunResult{Output: c.Display.Text(), Steps: c.CPU.Steps(), Transfers: c.Bus.TransferCount() - startTransfers, Registers: c.CPU.Registers()}, nil
}

func (c *Computer) Load(program []uint16) error {
	if err := c.Memory.Load(0, program); err != nil {
		return err
	}
	c.CPU.Reset()
	return nil
}

// RunInteractive executes a guest that intentionally keeps running, such as
// the snake game, until its context is cancelled or the CPU reports an error.
func (c *Computer) RunInteractive(ctx context.Context, program []uint16, stepDelay time.Duration) error {
	if err := c.Load(program); err != nil {
		return err
	}
	if stepDelay < 0 {
		stepDelay = 0
	}
	for {
		if err := c.CPU.Step(); err != nil {
			return err
		}
		if c.CPU.Halted() {
			return nil
		}
		timer := time.NewTimer(stepDelay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil
		case <-timer.C:
		}
	}
}
