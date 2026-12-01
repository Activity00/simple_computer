package io

import (
	"fmt"
	"sync"
)

const (
	FramebufferBase     uint16 = 0x0800
	FramebufferWidth           = 32
	FramebufferHeight          = 24
	FramebufferSize            = FramebufferWidth * FramebufferHeight
	VideoPresentAddress uint16 = 0x0FF1
)

// Frame is a complete snapshot of the guest's video memory.
// Pixels use a small palette index so the guest can draw with one 16-bit word.
type Frame struct {
	Width    int      `json:"width"`
	Height   int      `json:"height"`
	Pixels   []uint16 `json:"pixels"`
	Sequence uint64   `json:"sequence"`
}

type FramebufferAdapter struct {
	mu       sync.RWMutex
	pixels   []uint16
	sequence uint64
	frames   chan Frame
}

func NewFramebufferAdapter(frames chan Frame) *FramebufferAdapter {
	return &FramebufferAdapter{
		pixels: make([]uint16, FramebufferSize),
		frames: frames,
	}
}

func (f *FramebufferAdapter) Name() string { return "framebuffer" }

func (f *FramebufferAdapter) Read(address uint16) (uint16, error) {
	if int(address) >= len(f.pixels) {
		return 0, fmt.Errorf("framebuffer offset 0x%04X is out of range", address)
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.pixels[address], nil
}

func (f *FramebufferAdapter) Write(address, value uint16) error {
	if int(address) >= len(f.pixels) {
		return fmt.Errorf("framebuffer offset 0x%04X is out of range", address)
	}
	f.mu.Lock()
	f.pixels[address] = value
	f.mu.Unlock()
	return nil
}

func (f *FramebufferAdapter) Present() {
	f.mu.Lock()
	f.sequence++
	frame := Frame{
		Width:    FramebufferWidth,
		Height:   FramebufferHeight,
		Pixels:   append([]uint16(nil), f.pixels...),
		Sequence: f.sequence,
	}
	f.mu.Unlock()
	if f.frames == nil {
		return
	}
	select {
	case f.frames <- frame:
	default:
	}
}

func (f *FramebufferAdapter) Snapshot() Frame {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return Frame{
		Width:    FramebufferWidth,
		Height:   FramebufferHeight,
		Pixels:   append([]uint16(nil), f.pixels...),
		Sequence: f.sequence,
	}
}

type VideoControl struct {
	framebuffer *FramebufferAdapter
}

func NewVideoControl(framebuffer *FramebufferAdapter) *VideoControl {
	return &VideoControl{framebuffer: framebuffer}
}

func (v *VideoControl) Read(_ uint16) (uint16, error) { return 0, nil }

func (v *VideoControl) Write(_, _ uint16) error {
	v.framebuffer.Present()
	return nil
}
