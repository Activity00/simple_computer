package computer

import "testing"

func TestPowerUpRunsDemo(t *testing.T) {
	machine := NewComputer(nil, nil)
	result := machine.PowerUp()
	if result.Output != "HELLO, COMPUTER!\n" {
		t.Fatalf("output = %q", result.Output)
	}
	if result.Steps != 35 || result.Transfers != 52 {
		t.Fatalf("unexpected execution metrics: %+v", result)
	}
	second, err := machine.Run(DemoProgram(), DefaultMaxSteps)
	if err != nil {
		t.Fatal(err)
	}
	if second.Transfers != 52 {
		t.Fatalf("second run counted stale bus transfers: %+v", second)
	}
}
