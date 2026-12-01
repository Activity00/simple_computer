package snake

import (
	"simple_computer/computer"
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
