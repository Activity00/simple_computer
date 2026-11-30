package bus

// 地址解码器
type AddrDec struct {
	bus *Bus
}

func NewAddrDec(bus *Bus) *AddrDec {
	return &AddrDec{bus: bus}
}

func (d *AddrDec) Selected(address, start, end uint16) bool {
	return address >= start && address <= end
}
