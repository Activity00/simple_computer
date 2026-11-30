package memory

import (
	"fmt"
	"simple_computer/bus"
)

const Size64K = 1 << 16

type Memory64K struct {
	words []uint16
}

func NewMemory64K(systemBus *bus.Bus) *Memory64K {
	memory := &Memory64K{words: make([]uint16, Size64K)}
	if systemBus != nil {
		_ = systemBus.MapDevice(0x0000, 0xFFFF, memory)
	}
	return memory
}

func (m *Memory64K) Read(address uint16) (uint16, error) { return m.words[address], nil }

func (m *Memory64K) Write(address, value uint16) error {
	m.words[address] = value
	return nil
}

func (m *Memory64K) Load(start uint16, program []uint16) error {
	if uint32(start)+uint32(len(program)) > Size64K {
		return fmt.Errorf("program of %d words does not fit at 0x%04X", len(program), start)
	}
	copy(m.words[int(start):], program)
	return nil
}

func (m *Memory64K) Dump(start, end uint16) []uint16 {
	if end < start {
		return nil
	}
	result := make([]uint16, int(end-start)+1)
	copy(result, m.words[int(start):int(end)+1])
	return result
}
