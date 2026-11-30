package bus

import (
	"fmt"
	"sync"
)

const (
	AddrWidth = 16
	DataWidth = 16
	MasterCh  = 4
)

// Device is a memory-mapped component on the system bus.
type Device interface {
	Read(address uint16) (uint16, error)
	Write(address, value uint16) error
}

type mapping struct {
	start  uint16
	end    uint16
	device Device
}

// Bus models address, data, and control signals in one synchronous transfer.
// The latest mapping has priority, which lets an I/O device overlay RAM.
type Bus struct {
	width int

	mu       sync.Mutex
	address  uint16
	data     uint16
	read     bool
	transfer uint64
	mappings []mapping

	requests [MasterCh]bool
	grants   [MasterCh]bool
}

func NewBus(width int) *Bus {
	if width <= 0 || width > DataWidth {
		width = DataWidth
	}
	return &Bus{width: width}
}

func (b *Bus) MapDevice(start, end uint16, device Device) error {
	if start > end {
		return fmt.Errorf("invalid device range 0x%04X-0x%04X", start, end)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.mappings = append(b.mappings, mapping{start: start, end: end, device: device})
	return nil
}

func (b *Bus) Read(address uint16) (uint16, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	device, offset, err := b.route(address)
	if err != nil {
		return 0, err
	}
	b.address = address
	b.read = true
	b.transfer++
	b.data, err = device.Read(offset)
	return b.data, err
}

func (b *Bus) Write(address, value uint16) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	device, offset, err := b.route(address)
	if err != nil {
		return err
	}
	b.address = address
	b.data = value
	b.read = false
	b.transfer++
	return device.Write(offset, value)
}

func (b *Bus) route(address uint16) (Device, uint16, error) {
	for index := len(b.mappings) - 1; index >= 0; index-- {
		item := b.mappings[index]
		if address >= item.start && address <= item.end {
			return item.device, address - item.start, nil
		}
	}
	return nil, 0, fmt.Errorf("bus has no device at address 0x%04X", address)
}

func (b *Bus) Address() uint16 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.address
}

func (b *Bus) Data() uint16 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.data
}

func (b *Bus) TransferCount() uint64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.transfer
}

func (b *Bus) IsRead() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.read
}

func (b *Bus) Request(master uint8) bool {
	if master >= MasterCh {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests[master] = true
	for offset := uint8(0); offset < MasterCh; offset++ {
		candidate := (master + offset) % MasterCh
		if b.requests[candidate] {
			b.grants[candidate] = true
			return candidate == master
		}
	}
	return false
}

func (b *Bus) Release(master uint8) {
	if master >= MasterCh {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests[master] = false
	b.grants[master] = false
}

func (b *Bus) Granted(master uint8) bool {
	if master >= MasterCh {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.grants[master]
}

func (b *Bus) SetAddrValue(value uint16) { b.address = value }

func (b *Bus) SetDataValue(value uint16) { b.data = value }

func (b *Bus) SetAddrInputWire(index int, value bool) {
	if index < 0 || index >= AddrWidth {
		return
	}
	if value {
		b.address |= 1 << uint(index)
	} else {
		b.address &^= 1 << uint(index)
	}
}

func (b *Bus) GetAddrOutputWire(index int) bool {
	if index < 0 || index >= AddrWidth {
		return false
	}
	return b.address&(1<<uint(index)) != 0
}

func (b *Bus) String() string { return fmt.Sprintf("%016b", b.address) }
