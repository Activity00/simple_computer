package circuit

import "testing"

func TestLogicGates(t *testing.T) {
	and := NewANDGate()
	and.Update(true, true, false)
	if and.Output() {
		t.Fatal("AND should be false")
	}

	or := NewORGate()
	or.Update(false, true, false)
	if !or.Output() {
		t.Fatal("OR should be true")
	}

	not := NewNOTGate()
	not.Update(true)
	if not.Output() {
		t.Fatal("NOT should be false")
	}
}
