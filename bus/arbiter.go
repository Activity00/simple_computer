package bus

// Arbiter is the round-robin controller used by the bus model.
type Arbiter struct {
	bus   *Bus
	owner uint8
}

func NewArbiter(systemBus *Bus) *Arbiter { return &Arbiter{bus: systemBus} }

func (a *Arbiter) Arbitrate() uint8 {
	for offset := uint8(0); offset < MasterCh; offset++ {
		candidate := (a.owner + offset) % MasterCh
		if a.bus.requests[candidate] {
			a.owner = candidate
			return candidate
		}
	}
	return a.owner
}
