package cpu

import (
	"fmt"
	"simple_computer/bus"
	"simple_computer/io"
	"simple_computer/memory"
)

type Opcode uint16

const (
	NOP Opcode = iota
	LDI
	ADD
	STA
	LDA
	JMP
	JZ
	OUT
	IN
	HLT
	SUB
	XOR
	TAX
	LDAIndirect
	STAIndirect
	JNZ
)

type Registers struct {
	PC uint16
	A  uint16
	X  uint16
	Z  bool
}

type Trace struct {
	Step    uint64
	PC      uint16
	Word    uint16
	Opcode  Opcode
	Operand uint16
	Before  Registers
	After   Registers
}

type CPU struct {
	bus     *bus.Bus
	regs    Registers
	halted  bool
	steps   uint64
	lastErr error
	trace   []Trace
}

func NewCPU(systemBus *bus.Bus, _ *memory.Memory64K) *CPU { return &CPU{bus: systemBus} }

func (c *CPU) ConnectPeripheral(_ io.Peripheral) {}

func Encode(op Opcode, operand uint16) uint16 {
	return (uint16(op)&0x000F)<<12 | operand&0x0FFF
}

func Decode(word uint16) (Opcode, uint16) { return Opcode((word >> 12) & 0x000F), word & 0x0FFF }

func (c *CPU) Reset() {
	c.regs = Registers{}
	c.halted = false
	c.steps = 0
	c.lastErr = nil
	c.trace = c.trace[:0]
}

func (c *CPU) Registers() Registers { return c.regs }

func (c *CPU) Halted() bool { return c.halted }

func (c *CPU) Steps() uint64 { return c.steps }

func (c *CPU) Trace() []Trace {
	result := make([]Trace, len(c.trace))
	copy(result, c.trace)
	return result
}

func (c *CPU) Step() error {
	if c.halted {
		return nil
	}
	if c.lastErr != nil {
		return c.lastErr
	}

	before := c.regs
	pc := c.regs.PC
	word, err := c.bus.Read(pc)
	if err != nil {
		return c.fail(err)
	}
	op, operand := Decode(word)
	c.regs.PC++

	switch op {
	case NOP:
	case LDI:
		c.regs.A = operand
	case ADD:
		c.regs.A += operand
	case STA:
		if err := c.bus.Write(operand, c.regs.A); err != nil {
			return c.fail(err)
		}
	case LDA:
		value, err := c.bus.Read(operand)
		if err != nil {
			return c.fail(err)
		}
		c.regs.A = value
	case JMP:
		c.regs.PC = operand
	case JZ:
		if c.regs.Z {
			c.regs.PC = operand
		}
	case OUT:
		if err := c.bus.Write(operand, c.regs.A); err != nil {
			return c.fail(err)
		}
	case IN:
		value, err := c.bus.Read(operand)
		if err != nil {
			return c.fail(err)
		}
		c.regs.A = value
	case HLT:
		c.halted = true
	case SUB:
		c.regs.A -= operand
	case XOR:
		c.regs.A ^= operand
	case TAX:
		c.regs.X = c.regs.A
	case LDAIndirect:
		value, err := c.bus.Read(c.regs.X)
		if err != nil {
			return c.fail(err)
		}
		c.regs.A = value
	case STAIndirect:
		if err := c.bus.Write(c.regs.X, c.regs.A); err != nil {
			return c.fail(err)
		}
	case JNZ:
		if !c.regs.Z {
			c.regs.PC = operand
		}
	default:
		return c.fail(fmt.Errorf("unknown opcode 0x%X at PC 0x%04X", op, pc))
	}
	c.regs.Z = c.regs.A == 0
	c.steps++
	c.trace = append(c.trace, Trace{Step: c.steps, PC: pc, Word: word, Opcode: op, Operand: operand, Before: before, After: c.regs})
	return nil
}

func (c *CPU) Run(maxSteps uint64) error {
	for !c.halted && c.steps < maxSteps {
		if err := c.Step(); err != nil {
			return err
		}
	}
	if !c.halted {
		return fmt.Errorf("program did not halt after %d steps", maxSteps)
	}
	return nil
}

func (c *CPU) fail(err error) error {
	c.lastErr = err
	return err
}
