package io

import (
	"fmt"
	"simple_computer/bus"
)

const DisplayAddress uint16 = 0x0FF0

type DisplayAdapter struct {
	outputChannel chan *[160][240]byte
	text          []byte
}

func NewDisplayAdapter() *DisplayAdapter { return &DisplayAdapter{} }

func (d *DisplayAdapter) Name() string { return "display" }

func (d *DisplayAdapter) AttachScreen(outputChannel chan *[160][240]byte) {
	d.outputChannel = outputChannel
}

func (d *DisplayAdapter) Read(_ uint16) (uint16, error) {
	return 0, fmt.Errorf("display is write-only")
}

func (d *DisplayAdapter) Write(_ uint16, value uint16) error {
	d.text = append(d.text, byte(value))
	if d.outputChannel != nil {
		frame := new([160][240]byte)
		for index, character := range d.text {
			if index >= len(frame[0]) {
				break
			}
			frame[0][index] = character
		}
		select {
		case d.outputChannel <- frame:
		default:
		}
	}
	return nil
}

func (d *DisplayAdapter) Text() string { return string(d.text) }

func (d *DisplayAdapter) Reset() { d.text = d.text[:0] }

var _ bus.Device = (*DisplayAdapter)(nil)

type ScreenControl struct {
	adapter *DisplayAdapter
}

func NewScreenControl(adapter *DisplayAdapter, outputChannel chan *[160][240]byte, _ chan bool) *ScreenControl {
	adapter.AttachScreen(outputChannel)
	return &ScreenControl{adapter: adapter}
}
