package savefile

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// Reader wraps a bytes.Reader for little-endian binary parsing of .ess files.
// Uses a sticky error pattern: callers read multiple fields and check Err() once.
type Reader struct {
	r   *bytes.Reader
	err error
}

func NewReader(data []byte) *Reader {
	return &Reader{r: bytes.NewReader(data)}
}

func (r *Reader) Err() error    { return r.err }
func (r *Reader) Offset() int64 { return int64(r.r.Size()) - int64(r.r.Len()) }

func (r *Reader) Uint8() uint8 {
	if r.err != nil {
		return 0
	}
	var v uint8
	r.err = binary.Read(r.r, binary.LittleEndian, &v)
	return v
}

func (r *Reader) Uint16() uint16 {
	if r.err != nil {
		return 0
	}
	var v uint16
	r.err = binary.Read(r.r, binary.LittleEndian, &v)
	return v
}

func (r *Reader) Uint32() uint32 {
	if r.err != nil {
		return 0
	}
	var v uint32
	r.err = binary.Read(r.r, binary.LittleEndian, &v)
	return v
}

func (r *Reader) Int32() int32 {
	if r.err != nil {
		return 0
	}
	var v int32
	r.err = binary.Read(r.r, binary.LittleEndian, &v)
	return v
}

func (r *Reader) Float32() float32 {
	if r.err != nil {
		return 0
	}
	var v uint32
	r.err = binary.Read(r.r, binary.LittleEndian, &v)
	return math.Float32frombits(v)
}

func (r *Reader) Bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	buf := make([]byte, n)
	_, r.err = io.ReadFull(r.r, buf)
	return buf
}

// WString reads a uint16 length-prefixed string.
func (r *Reader) WString() string {
	length := r.Uint16()
	if r.err != nil {
		return ""
	}
	buf := r.Bytes(int(length))
	return string(buf)
}

// Vsval reads a variable-size value.
// Bottom 2 bits of first byte encode total byte count:
// 0 = 1 byte (6 bits of data), 1 = 2 bytes (14 bits), 2 = 4 bytes (30 bits).
// Value = raw >> 2.
func (r *Reader) Vsval() uint32 {
	first := r.Uint8()
	if r.err != nil {
		return 0
	}
	switch first & 0x03 {
	case 0:
		return uint32(first) >> 2
	case 1:
		second := r.Uint8()
		return (uint32(second)<<8 | uint32(first)) >> 2
	case 2:
		b := r.Bytes(3)
		if r.err != nil {
			return 0
		}
		val := uint32(first) | uint32(b[0])<<8 | uint32(b[1])<<16 | uint32(b[2])<<24
		return val >> 2
	default:
		r.err = fmt.Errorf("invalid vsval type bits: %d", first&0x03)
		return 0
	}
}

// RefIDType indicates how to interpret a RefID.
type RefIDType byte

const (
	RefIDFormIDArray RefIDType = 0 // Index into formID array (value-1, or 0 → 0x0)
	RefIDDefault     RefIDType = 1 // Base game (Skyrim.esm, high byte 0x00)
	RefIDCreated     RefIDType = 2 // Runtime-created (high byte 0xFF)
	RefIDUnused      RefIDType = 3
)

// RefID is a 3-byte form reference stored in save files.
type RefID struct {
	Type  RefIDType
	Value uint32 // Lower 22 bits
}

// ReadRefID reads a 3-byte RefID.
func (r *Reader) ReadRefID() RefID {
	b := r.Bytes(3)
	if r.err != nil {
		return RefID{}
	}
	typeBits := RefIDType(b[0] >> 6)
	value := uint32(b[0]&0x3F)<<16 | uint32(b[1])<<8 | uint32(b[2])
	return RefID{Type: typeBits, Value: value}
}

// Resolve converts a RefID to an absolute FormID.
func (rid RefID) Resolve(formIDArray []uint32) (uint32, error) {
	switch rid.Type {
	case RefIDDefault:
		return rid.Value, nil
	case RefIDFormIDArray:
		if rid.Value == 0 {
			return 0, nil
		}
		idx := rid.Value - 1
		if int(idx) >= len(formIDArray) {
			return 0, fmt.Errorf("RefID index %d out of range (array has %d entries)", idx, len(formIDArray))
		}
		return formIDArray[idx], nil
	case RefIDCreated:
		return 0xFF000000 | rid.Value, nil
	default:
		return 0, fmt.Errorf("unsupported RefID type: %d", rid.Type)
	}
}

// Skip advances the reader by n bytes.
func (r *Reader) Skip(n int) {
	if r.err != nil {
		return
	}
	_, r.err = r.r.Seek(int64(n), io.SeekCurrent)
}
