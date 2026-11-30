package bus

type MasterMux struct {
	bus *Bus
}

func NewMasterMux(bus *Bus) *MasterMux {
	return &MasterMux{bus: bus}
}
