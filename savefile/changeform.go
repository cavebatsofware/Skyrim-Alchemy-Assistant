package savefile

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
)

// ChangeForm represents a parsed change form entry from the save file.
type ChangeForm struct {
	FormID      uint32 // Resolved absolute FormID
	ChangeFlags uint32
	FormType    uint8 // Lower 6 bits of the type byte
	Version     uint8
	Data        []byte // Decompressed change form data
}

// findPlayerChangeForm iterates through change forms to find the player (FormID 0x14).
func findPlayerChangeForm(data []byte, offset uint32, count uint32, formIDArray []uint32) (*ChangeForm, error) {
	r := NewReader(data[offset:])

	for i := uint32(0); i < count; i++ {
		startOff := r.Offset()
		refID := r.ReadRefID()
		changeFlags := r.Uint32()
		typeByte := r.Uint8()
		version := r.Uint8()

		if r.Err() != nil {
			return nil, fmt.Errorf("read change form header %d at offset %d: %w", i, startOff, r.Err())
		}

		// Decode length field size from top 2 bits
		lengthSize := typeByte >> 6
		formType := typeByte & 0x3F

		var length1, length2 uint32
		switch lengthSize {
		case 0:
			length1 = uint32(r.Uint8())
			length2 = uint32(r.Uint8())
		case 1:
			length1 = uint32(r.Uint16())
			length2 = uint32(r.Uint16())
		case 2:
			length1 = r.Uint32()
			length2 = r.Uint32()
		}

		if r.Err() != nil {
			return nil, fmt.Errorf("read change form lengths %d: %w", i, r.Err())
		}

		// Resolve the RefID to an absolute FormID
		absFormID, err := refID.Resolve(formIDArray)
		if err != nil {
			// Skip unresolvable entries
			r.Skip(int(length1))
			continue
		}

		if absFormID == 0x00000014 {
			// Found the player
			cfData := r.Bytes(int(length1))
			if r.Err() != nil {
				return nil, fmt.Errorf("read player change form data: %w", r.Err())
			}

			// If length2 != 0, data is zlib-compressed
			if length2 != 0 {
				cfData, err = decompressChangeForm(cfData, length2)
				if err != nil {
					return nil, fmt.Errorf("decompress player change form: %w", err)
				}
			}

			return &ChangeForm{
				FormID:      absFormID,
				ChangeFlags: changeFlags,
				FormType:    formType,
				Version:     version,
				Data:        cfData,
			}, nil
		}

		// Skip this change form's data
		r.Skip(int(length1))
	}

	return nil, fmt.Errorf("player change form (FormID 0x14) not found in %d change forms", count)
}

// decompressChangeForm decompresses zlib-compressed change form data.
func decompressChangeForm(compressed []byte, uncompressedLen uint32) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	buf := make([]byte, uncompressedLen)
	_, err = io.ReadFull(zr, buf)
	return buf, err
}
