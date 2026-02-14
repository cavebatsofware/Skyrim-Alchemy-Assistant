package savefile

import "testing"

func TestVsval1Byte(t *testing.T) {
	// 0x08 → type bits 00 (1 byte), value = 0x08 >> 2 = 2
	r := NewReader([]byte{0x08})
	got := r.Vsval()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if got != 2 {
		t.Errorf("Vsval(0x08) = %d, want 2", got)
	}
}

func TestVsval2Byte(t *testing.T) {
	// Type bits 01 (2 bytes): value = raw >> 2
	// raw = 0x0401 (little-endian: bytes 0x01, 0x04) → 0x0401 >> 2 = 256
	r := NewReader([]byte{0x01, 0x04})
	got := r.Vsval()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if got != 256 {
		t.Errorf("Vsval(0x01, 0x04) = %d, want 256", got)
	}
}

func TestVsval4Byte(t *testing.T) {
	// Type bits 10 (4 bytes): raw = 0x00010002 → 0x00010002 >> 2 = 16384
	// Little-endian bytes: 0x02, 0x00, 0x01, 0x00
	r := NewReader([]byte{0x02, 0x00, 0x01, 0x00})
	got := r.Vsval()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if got != 16384 {
		t.Errorf("Vsval 4-byte = %d, want 16384", got)
	}
}

func TestVsvalZero(t *testing.T) {
	r := NewReader([]byte{0x00})
	got := r.Vsval()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if got != 0 {
		t.Errorf("Vsval(0x00) = %d, want 0", got)
	}
}

func TestRefIDDefault(t *testing.T) {
	// Type 01 (default), value 0x000014
	// byte0 = 0x40 | 0x00 = 0x40 (type=01, upper 6 bits of value = 0)
	// byte1 = 0x00, byte2 = 0x14
	r := NewReader([]byte{0x40, 0x00, 0x14})
	rid := r.ReadRefID()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if rid.Type != RefIDDefault {
		t.Errorf("type = %d, want RefIDDefault (1)", rid.Type)
	}
	if rid.Value != 0x14 {
		t.Errorf("value = 0x%X, want 0x14", rid.Value)
	}

	resolved, err := rid.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != 0x14 {
		t.Errorf("resolved = 0x%X, want 0x14", resolved)
	}
}

func TestRefIDFormIDArray(t *testing.T) {
	// Type 00 (formIDArray index), value 2 → index into array at position 2-1=1
	// byte0 = 0x00 | 0x00 = 0x00 (type=00, upper bits = 0)
	// byte1 = 0x00, byte2 = 0x02 → value = 2
	r := NewReader([]byte{0x00, 0x00, 0x02})
	rid := r.ReadRefID()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if rid.Type != RefIDFormIDArray {
		t.Errorf("type = %d, want RefIDFormIDArray (0)", rid.Type)
	}

	formIDs := []uint32{0x01000800, 0x02003345}
	resolved, err := rid.Resolve(formIDs)
	if err != nil {
		t.Fatal(err)
	}
	if resolved != 0x02003345 {
		t.Errorf("resolved = 0x%08X, want 0x02003345", resolved)
	}
}

func TestRefIDFormIDArrayZero(t *testing.T) {
	// Value 0 → FormID 0x00000000
	r := NewReader([]byte{0x00, 0x00, 0x00})
	rid := r.ReadRefID()
	resolved, err := rid.Resolve([]uint32{0x01000800})
	if err != nil {
		t.Fatal(err)
	}
	if resolved != 0 {
		t.Errorf("resolved = 0x%X, want 0", resolved)
	}
}

func TestWString(t *testing.T) {
	// uint16 length = 4, then "Maya"
	data := []byte{0x04, 0x00, 'M', 'a', 'y', 'a'}
	r := NewReader(data)
	s := r.WString()
	if r.Err() != nil {
		t.Fatal(r.Err())
	}
	if s != "Maya" {
		t.Errorf("WString = %q, want \"Maya\"", s)
	}
}
