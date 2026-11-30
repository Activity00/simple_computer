package io

import (
	"fmt"
	"sync"
)

const KeyboardAddress uint16 = 0x0FE0

type KeyPress struct {
	Value  int
	IsDown bool
}

type KeyboardAdapter struct {
	mu    sync.Mutex
	queue []uint16
}

func NewKeyboardAdapter() *KeyboardAdapter { return &KeyboardAdapter{} }

func (k *KeyboardAdapter) Name() string { return "keyboard" }

func (k *KeyboardAdapter) Push(key KeyPress) {
	if !key.IsDown {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.queue = append(k.queue, uint16(key.Value))
}

func (k *KeyboardAdapter) Read(_ uint16) (uint16, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if len(k.queue) == 0 {
		return 0, nil
	}
	value := k.queue[0]
	k.queue = k.queue[1:]
	return value, nil
}

func (k *KeyboardAdapter) Write(_, _ uint16) error {
	return fmt.Errorf("keyboard is read-only")
}
