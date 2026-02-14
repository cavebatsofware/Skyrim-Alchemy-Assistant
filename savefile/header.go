package savefile

import "fmt"

const magic = "TESV_SAVEGAME"

// Header contains metadata from the save file header.
type Header struct {
	Version         uint32
	SaveNumber      uint32
	PlayerName      string
	PlayerLevel     uint32
	PlayerLocation  string
	GameDate        string
	PlayerRaceEdID  string
	PlayerSex       uint16
	PlayerCurExp    float32
	PlayerLvlUpExp  float32
	Filetime        [8]byte
	ShotWidth       uint32
	ShotHeight      uint32
	CompressionType uint16
}

// parseMagic verifies the save file magic bytes.
func parseMagic(r *Reader) error {
	b := r.Bytes(len(magic))
	if r.Err() != nil {
		return fmt.Errorf("read magic: %w", r.Err())
	}
	if string(b) != magic {
		return fmt.Errorf("not a Skyrim save file (got %q)", string(b))
	}
	return nil
}

// parseHeader reads the save file header.
func parseHeader(r *Reader) (*Header, error) {
	_ = r.Uint32() // headerSize
	h := &Header{
		Version:    r.Uint32(),
		SaveNumber: r.Uint32(),
	}
	h.PlayerName = r.WString()
	h.PlayerLevel = r.Uint32()
	h.PlayerLocation = r.WString()
	h.GameDate = r.WString()
	h.PlayerRaceEdID = r.WString()
	h.PlayerSex = r.Uint16()
	h.PlayerCurExp = r.Float32()
	h.PlayerLvlUpExp = r.Float32()
	ft := r.Bytes(8)
	if ft != nil {
		copy(h.Filetime[:], ft)
	}
	h.ShotWidth = r.Uint32()
	h.ShotHeight = r.Uint32()

	if h.Version >= 12 {
		h.CompressionType = r.Uint16()
	}

	if r.Err() != nil {
		return nil, fmt.Errorf("parse header: %w", r.Err())
	}
	return h, nil
}

// skipScreenshot skips the screenshot data.
func skipScreenshot(r *Reader, h *Header) {
	var bytesPerPixel uint32 = 3 // LE: RGB
	if h.Version >= 12 {
		bytesPerPixel = 4 // SE: RGBA
	}
	r.Skip(int(bytesPerPixel * h.ShotWidth * h.ShotHeight))
}
