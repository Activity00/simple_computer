package cpu

import (
	"simple_computer/bus"
	"simple_computer/memory"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	word := Encode(LDI, 0x345)
	op, operand := Decode(word)
	if op != LDI || operand != 0x345 {
		t.Fatalf("decoded 0x%04X as %v 0x%03X", word, op, operand)
	}
}

func TestCPUAddsAndStores(t *testing.T) {
	systemBus := bus.NewBus(16)
	ram := memory.NewMemory64K(systemBus)
	program := []uint16{
		Encode(LDI, 2),
		Encode(ADD, 3),
		Encode(STA, 0x0200),
		Encode(HLT, 0),
	}
	if err := ram.Load(0, program); err != nil {
		t.Fatal(err)
	}
	cpu := NewCPU(systemBus, ram)
	if err := cpu.Run(10); err != nil {
		t.Fatal(err)
	}
	value, err := systemBus.Read(0x0200)
	if err != nil || value != 5 {
		t.Fatalf("stored value = %d, %v", value, err)
	}
}

func TestCPUIndirectMemoryAndConditionalJump(t *testing.T) {
	systemBus := bus.NewBus(16)
	ram := memory.NewMemory64K(systemBus)
	program := []uint16{
		Encode(LDI, 0x0200),
		Encode(TAX, 0),
		Encode(LDI, 0x0123),
		Encode(STAIndirect, 0),
		Encode(LDA, 0x0200),
		Encode(JNZ, 8),
		Encode(HLT, 0),
		Encode(NOP, 0),
		Encode(LDI, 0x0042),
		Encode(HLT, 0),
	}
	if err := ram.Load(0, program); err != nil {
		t.Fatal(err)
	}
	processor := NewCPU(systemBus, ram)
	if err := processor.Run(20); err != nil {
		t.Fatal(err)
	}
	if processor.Registers().A != 0x0042 || processor.Registers().X != 0x0200 {
		t.Fatalf("unexpected registers: %+v", processor.Registers())
	}
}
