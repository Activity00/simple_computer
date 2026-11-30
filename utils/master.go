package utils

import "simple_computer/bus"

type MasterInterface interface {
	SendRequestWire(value bool)
	GrantSuccess() bool
}

type Master struct {
	Bus   *bus.Bus
	ID    uint8
	grant bool
}

func NewMaster(systemBus *bus.Bus, id uint8) *Master { return &Master{Bus: systemBus, ID: id} }

func (master *Master) SendRequestWire(value bool) {
	if value {
		master.grant = master.Bus.Request(master.ID)
		return
	}
	master.Bus.Release(master.ID)
	master.grant = false
}

func (master *Master) GrantSuccess() bool { return master.grant }
