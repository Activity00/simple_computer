package bus

import "testing"

type testDevice struct{ value uint16 }

func (d *testDevice) Read(_ uint16) (uint16, error) { return d.value, nil }

func (d *testDevice) Write(_, value uint16) error {
	d.value = value
	return nil
}

func TestBusRoutesToLatestMapping(t *testing.T) {
	systemBus := NewBus(16)
	ram := &testDevice{value: 0x1111}
	device := &testDevice{value: 0x2222}
	if err := systemBus.MapDevice(0x0000, 0xFFFF, ram); err != nil {
		t.Fatal(err)
	}
	if err := systemBus.MapDevice(0x00F0, 0x00F0, device); err != nil {
		t.Fatal(err)
	}

	value, err := systemBus.Read(0x00F0)
	if err != nil || value != 0x2222 {
		t.Fatalf("overlay read = 0x%04X, %v", value, err)
	}
	if err := systemBus.Write(0x00F0, 0xABCD); err != nil {
		t.Fatal(err)
	}
	if device.value != 0xABCD || ram.value != 0x1111 {
		t.Fatalf("overlay write reached wrong device")
	}
}

func TestBusTracksTransfers(t *testing.T) {
	systemBus := NewBus(16)
	if err := systemBus.MapDevice(0, 0, &testDevice{}); err != nil {
		t.Fatal(err)
	}
	if _, err := systemBus.Read(0); err != nil {
		t.Fatal(err)
	}
	if err := systemBus.Write(0, 7); err != nil {
		t.Fatal(err)
	}
	if systemBus.TransferCount() != 2 || systemBus.IsRead() {
		t.Fatalf("unexpected bus state: transfers=%d read=%t", systemBus.TransferCount(), systemBus.IsRead())
	}
}
