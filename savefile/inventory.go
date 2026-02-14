package savefile

import "fmt"

// ACHR Change Flag for inventory presence (UESP: CHANGE_REFR_INVENTORY, bit 5).
const changeFlagRefrInventory = 0x00000020

// InventoryItem represents a single item in the player's inventory.
type InventoryItem struct {
	RefID RefID
	Count int32
}

// parsePlayerInventory extracts inventory items from a player ACHR change form.
//
// Strategy: The ACHR data has many optional sections before the inventory whose
// exact layout depends on underdocumented actor-specific flags. Rather than
// parsing every preceding section, we:
//  1. Scan every byte position for simple items (8 bytes) whose RefID resolves
//     to a known ingredient — these are anchors.
//  2. Expand each anchor into a run of contiguous simple items (including
//     non-ingredient items like gear, potions, etc.).
//  3. Scan the inventory region for ingredient items with per-item extras
//     (non-zero vsval at byte 7) that the simple scan missed.
func parsePlayerInventory(cf *ChangeForm, formIDArray []uint32, ingredientLookup map[uint32]string) ([]InventoryItem, error) {
	if cf.ChangeFlags&changeFlagRefrInventory == 0 {
		return nil, fmt.Errorf("player change form has no inventory flag (flags=0x%08X)", cf.ChangeFlags)
	}

	return extractInventoryItems(cf.Data, formIDArray, ingredientLookup)
}

// isIngredientAt checks if the 8 bytes at position i look like a simple
// inventory item whose RefID resolves to a known ingredient.
func isIngredientAt(data []byte, i int, formIDArray []uint32, ingredientLookup map[uint32]string) bool {
	if i+8 > len(data) || !isSimpleItem(data[i:i+8]) {
		return false
	}
	rid := decodeRefIDBytes(data[i:])
	absFormID, err := rid.Resolve(formIDArray)
	if err != nil {
		return false
	}
	_, ok := ingredientLookup[absFormID]
	return ok
}

// extractInventoryItems finds inventory items in the ACHR data using three phases:
//  1. Scan for byte positions that are confirmed simple ingredients (anchors)
//  2. Expand each anchor into a run of contiguous simple items (8 bytes each)
//  3. Scan the inventory region for ingredient items with per-item extras
func extractInventoryItems(data []byte, formIDArray []uint32, ingredientLookup map[uint32]string) ([]InventoryItem, error) {
	// Phase 1: scan the entire data for positions that are confirmed simple ingredients.
	var anchors []int
	for i := 0; i+8 <= len(data); i++ {
		if isIngredientAt(data, i, formIDArray, ingredientLookup) {
			anchors = append(anchors, i)
		}
	}

	if len(anchors) == 0 {
		return nil, fmt.Errorf("no ingredient found in %d bytes of ACHR data", len(data))
	}

	// Phase 2: expand each anchor into a full run of contiguous simple items.
	collected := make(map[int]bool)
	var items []InventoryItem

	for _, anchor := range anchors {
		if collected[anchor] {
			continue
		}

		// Walk backward to find run start.
		start := anchor
		for start >= 8 && !collected[start-8] && isSimpleItem(data[start-8:start]) {
			start -= 8
		}

		// Walk forward collecting simple items.
		for pos := start; pos+8 <= len(data); pos += 8 {
			if collected[pos] {
				break
			}
			if !isSimpleItem(data[pos : pos+8]) {
				break
			}
			collected[pos] = true
			rid := decodeRefIDBytes(data[pos:])
			items = append(items, InventoryItem{
				RefID: rid,
				Count: decodeInt32LE(data[pos+3:]),
			})
		}
	}

	if len(items) < 5 {
		return nil, fmt.Errorf("only found %d items (expected more), anchors at %d positions", len(items), len(anchors))
	}

	// Phase 3: scan for ingredient items with per-item extras.
	// Some items (favorited, quest-flagged, etc.) have a non-zero vsval after
	// the count, so they don't match the simple 8-byte pattern. We scan within
	// the inventory region (bounded by simple item positions ± margin) for
	// RefID + count sequences that resolve to known ingredients not already found.
	foundFormIDs := make(map[uint32]bool)
	for _, item := range items {
		if absFormID, err := item.RefID.Resolve(formIDArray); err == nil {
			foundFormIDs[absFormID] = true
		}
	}

	// Determine inventory region from collected simple item positions.
	minPos := len(data)
	maxPos := 0
	for pos := range collected {
		if pos < minPos {
			minPos = pos
		}
		if pos > maxPos {
			maxPos = pos
		}
	}
	// Items with extras may appear before/after the simple item region.
	// Use a generous margin: items with extras can be ~100 bytes each,
	// and there might be dozens of them, so 4096 bytes covers ~40 such items.
	const margin = 4096
	scanStart := minPos - margin
	if scanStart < 0 {
		scanStart = 0
	}
	scanEnd := maxPos + margin
	if scanEnd > len(data) {
		scanEnd = len(data)
	}

	for i := scanStart; i+8 <= scanEnd; i++ {
		rid := decodeRefIDBytes(data[i:])
		if rid.Type > 2 {
			continue
		}
		if rid.Value == 0 {
			continue
		}
		// Byte 7 is the vsval extra count. For items with extras it must be
		// a valid 1-byte vsval encoding a small value (1-10): bottom 2 bits = 00,
		// upper 6 bits = count. Skip byte[7]==0x00 (simple items, already handled).
		extraByte := data[i+7]
		if extraByte == 0x00 || extraByte&0x03 != 0 {
			continue
		}
		extraCount := extraByte >> 2
		if extraCount < 1 || extraCount > 10 {
			continue
		}
		absFormID, err := rid.Resolve(formIDArray)
		if err != nil {
			continue
		}
		if foundFormIDs[absFormID] {
			continue
		}
		if _, ok := ingredientLookup[absFormID]; !ok {
			continue
		}
		countVal := decodeInt32LE(data[i+3:])
		if countVal <= 0 || countVal > 10000 {
			continue
		}
		foundFormIDs[absFormID] = true
		items = append(items, InventoryItem{
			RefID: rid,
			Count: countVal,
		})
	}

	return items, nil
}

// decodeRefIDBytes decodes a RefID from 3 bytes at the start of b.
func decodeRefIDBytes(b []byte) RefID {
	return RefID{
		Type:  RefIDType(b[0] >> 6),
		Value: uint32(b[0]&0x3F)<<16 | uint32(b[1])<<8 | uint32(b[2]),
	}
}

// decodeInt32LE decodes a little-endian int32 from 4 bytes at the start of b.
func decodeInt32LE(b []byte) int32 {
	return int32(b[0]) | int32(b[1])<<8 | int32(b[2])<<16 | int32(b[3])<<24
}

// isSimpleItem checks if 8 bytes look like a simple inventory item with no extras.
func isSimpleItem(b []byte) bool {
	rid := decodeRefIDBytes(b)
	if rid.Type > 2 {
		return false
	}
	if rid.Value == 0 {
		return false
	}
	countVal := decodeInt32LE(b[3:])
	if countVal == 0 || countVal > 10000 || countVal < -10000 {
		return false
	}
	return b[7] == 0x00
}
