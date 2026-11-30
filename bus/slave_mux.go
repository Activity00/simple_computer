package bus

type SlaveMux struct {
	bus *Bus
}

func NewSlaveMux(bus *Bus) *SlaveMux {
	return &SlaveMux{bus: bus}
}
