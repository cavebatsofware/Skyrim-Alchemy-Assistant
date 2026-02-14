package savefile

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// IngredientEntry represents one alchemy ingredient found in the player's inventory.
type IngredientEntry struct {
	Name  string
	Count int32
}

// ParseInventory reads a Skyrim SE save file (.ess) and extracts the player's
// alchemy ingredient inventory.
func ParseInventory(path string) ([]IngredientEntry, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read save file: %w", err)
	}

	r := NewReader(raw)

	// 1. Verify magic
	if err := parseMagic(r); err != nil {
		return nil, err
	}

	// 2. Parse header
	header, err := parseHeader(r)
	if err != nil {
		return nil, err
	}

	if header.Version < 12 {
		return nil, fmt.Errorf("unsupported save version %d (need SE version 12+)", header.Version)
	}

	// 3. Skip screenshot
	skipScreenshot(r, header)
	if r.Err() != nil {
		return nil, fmt.Errorf("skip screenshot: %w", r.Err())
	}

	// Record offset where compressed data starts (for adjusting absolute offsets)
	preCompressOffset := r.Offset()

	// 4. Decompress
	data, err := readCompressedData(r, header.CompressionType)
	if err != nil {
		return nil, fmt.Errorf("decompress: %w", err)
	}

	// 5. Parse decompressed data
	dr := NewReader(data)

	formVersion := dr.Uint8()

	// 6. Parse plugin list
	plugins, err := parsePluginInfo(dr)
	if err != nil {
		return nil, err
	}

	// Light plugins (SE, formVersion >= 78)
	if formVersion >= 78 {
		parseLightPluginInfo(dr)
	}

	// 7. Parse file location table
	flt := parseFileLocationTable(dr)
	if dr.Err() != nil {
		return nil, fmt.Errorf("parse file location table: %w", dr.Err())
	}

	// File location table offsets are absolute within the logical (uncompressed)
	// file. The decompressed stream maps to the file starting right after the
	// screenshot, so we subtract that file position to get decompressed offsets.
	offsetBase := uint32(preCompressOffset)

	// 8. Read formID array (adjusting absolute offset to decompressed data offset)
	formIDArrayOff := flt.FormIDArrayCountOffset - offsetBase
	formIDArray, err := readFormIDArray(data, formIDArrayOff)
	if err != nil {
		return nil, fmt.Errorf("read formID array: %w", err)
	}

	// 9. Find player change form
	changeFormsOff := flt.ChangeFormsOffset - offsetBase
	playerCF, err := findPlayerChangeForm(data, changeFormsOff, flt.ChangeFormCount, formIDArray)
	if err != nil {
		return nil, err
	}

	// 10. Build ingredient lookup from plugin load order
	ingredientLookup := BuildFormIDLookup(plugins)

	// 11. Parse player inventory (needs formIDArray + ingredientLookup to
	// scan past items with extras and find ingredients at any alignment)
	inventory, err := parsePlayerInventory(playerCF, formIDArray, ingredientLookup)
	if err != nil {
		return nil, fmt.Errorf("parse inventory: %w", err)
	}

	// 12. Resolve inventory items to ingredient names
	var results []IngredientEntry
	for _, item := range inventory {
		absFormID, err := item.RefID.Resolve(formIDArray)
		if err != nil {
			continue
		}
		if name, ok := ingredientLookup[absFormID]; ok {
			results = append(results, IngredientEntry{Name: name, Count: item.Count})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Name < results[j].Name
	})

	return results, nil
}

// parsePluginInfo reads the plugin list from the decompressed data.
func parsePluginInfo(r *Reader) ([]string, error) {
	_ = r.Uint32() // pluginInfoSize
	pluginCount := r.Uint8()
	if r.Err() != nil {
		return nil, fmt.Errorf("read plugin info: %w", r.Err())
	}

	plugins := make([]string, pluginCount)
	for i := range plugins {
		plugins[i] = r.WString()
	}
	if r.Err() != nil {
		return nil, fmt.Errorf("read plugin list: %w", r.Err())
	}
	return plugins, nil
}

// parseLightPluginInfo reads the light plugin list (ESL files, SE only).
func parseLightPluginInfo(r *Reader) []string {
	count := r.Uint16()
	if r.Err() != nil {
		return nil
	}
	plugins := make([]string, count)
	for i := range plugins {
		plugins[i] = r.WString()
	}
	return plugins
}

// FileLocationTable contains offsets and counts for locating data in the save.
type FileLocationTable struct {
	FormIDArrayCountOffset uint32
	UnknownTable3Offset    uint32
	GlobalDataTable1Offset uint32
	GlobalDataTable2Offset uint32
	ChangeFormsOffset      uint32
	GlobalDataTable3Offset uint32
	GlobalDataTable1Count  uint32
	GlobalDataTable2Count  uint32
	GlobalDataTable3Count  uint32
	ChangeFormCount        uint32
}

func parseFileLocationTable(r *Reader) FileLocationTable {
	flt := FileLocationTable{
		FormIDArrayCountOffset: r.Uint32(),
		UnknownTable3Offset:    r.Uint32(),
		GlobalDataTable1Offset: r.Uint32(),
		GlobalDataTable2Offset: r.Uint32(),
		ChangeFormsOffset:      r.Uint32(),
		GlobalDataTable3Offset: r.Uint32(),
		GlobalDataTable1Count:  r.Uint32(),
		GlobalDataTable2Count:  r.Uint32(),
		GlobalDataTable3Count:  r.Uint32(),
		ChangeFormCount:        r.Uint32(),
	}
	// Skip 15 unused uint32s
	r.Skip(15 * 4)
	return flt
}

// readFormIDArray reads the formID array from the decompressed data at the given offset.
func readFormIDArray(data []byte, offset uint32) ([]uint32, error) {
	if int(offset) >= len(data) {
		return nil, fmt.Errorf("formIDArray offset %d out of range (data len %d)", offset, len(data))
	}
	r := NewReader(data[offset:])
	count := r.Uint32()
	if r.Err() != nil {
		return nil, fmt.Errorf("read formIDArray count: %w", r.Err())
	}
	arr := make([]uint32, count)
	for i := range arr {
		arr[i] = r.Uint32()
	}
	if r.Err() != nil {
		return nil, fmt.Errorf("read formIDArray entries: %w", r.Err())
	}
	return arr, nil
}

// BuildFormIDLookup creates a map from absolute FormID → ingredient name,
// using the save's plugin list to determine DLC load order indices.
func BuildFormIDLookup(plugins []string) map[uint32]string {
	lookup := make(map[uint32]string, len(AllIngredientFormIDs))

	// Map plugin name (lowercased) → load order index
	pluginIndex := make(map[string]uint8, len(plugins))
	for i, p := range plugins {
		pluginIndex[strings.ToLower(p)] = uint8(i)
	}

	for _, ifid := range AllIngredientFormIDs {
		idx, ok := pluginIndex[strings.ToLower(ifid.Plugin)]
		if !ok {
			continue // DLC not loaded
		}
		absFormID := uint32(idx)<<24 | (ifid.LocalID & 0x00FFFFFF)
		lookup[absFormID] = ifid.Name
	}

	return lookup
}
