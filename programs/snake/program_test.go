package snake

import (
	"simple_computer/computer"
	"simple_computer/io"
	"testing"
)

func TestProgramDrawsInitialBoard(t *testing.T) {
	program, err := Program()
	if err != nil {
		t.Fatal(err)
	}
	if len(program) == 0 || len(program) >= 0x0200 {
		t.Fatalf("program length %d cannot fit before guest state", len(program))
	}

	machine := computer.NewVisualComputer(nil)
	if err := machine.Load(program); err != nil {
		t.Fatal(err)
	}
	for machine.Video.Snapshot().Sequence == 0 {
		if err := machine.CPU.Step(); err != nil {
			t.Fatal(err)
		}
	}
	frame := machine.Video.Snapshot()
	nonZero := 0
	for _, pixel := range frame.Pixels {
		if pixel != 0 {
			nonZero++
		}
	}
	if nonZero != 6 {
		t.Fatalf("initial snake frame has %d colored cells", nonZero)
	}
}

func TestProgramAcceptsEveryDirection(t *testing.T) {
	tests := []struct {
		name     string
		key      int
		expected uint16
	}{
		{name: "up", key: 1, expected: 5*io.FramebufferWidth + 5 - io.FramebufferWidth},
		{name: "down", key: 2, expected: 5*io.FramebufferWidth + 5 + io.FramebufferWidth},
		{name: "left", key: 3, expected: 5*io.FramebufferWidth + 5 - 1},
		{name: "right", key: 4, expected: 5*io.FramebufferWidth + 5 + 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program, err := Program()
			if err != nil {
				t.Fatal(err)
			}
			machine := computer.NewVisualComputer(nil)
			if err := machine.Load(program); err != nil {
				t.Fatal(err)
			}
			for machine.Video.Snapshot().Sequence == 0 {
				if err := machine.CPU.Step(); err != nil {
					t.Fatal(err)
				}
			}
			machine.Keyboard.Push(io.KeyPress{Value: test.key, IsDown: true})
			for machine.Video.Snapshot().Sequence < 2 {
				if err := machine.CPU.Step(); err != nil {
					t.Fatal(err)
				}
			}
			headIndex, err := machine.Bus.Read(0x0203)
			if err != nil {
				t.Fatal(err)
			}
			if headIndex != test.expected {
				t.Fatalf("head index = %d, want %d", headIndex, test.expected)
			}
		})
	}
}
