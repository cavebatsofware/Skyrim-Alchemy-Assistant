package alchemy

import (
	"strings"
	"testing"
)

func TestSearchRestoreHealthRestoreStamina(t *testing.T) {
	pt := PotionTypePotion
	criteria := SearchCriteria{
		WantEffects: []string{"Restore Health", "Restore Stamina"},
		Type:        &pt,
	}

	results := Search(criteria)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}

	// Charred Skeever Hide + Eye of Sabre Cat should be among results.
	found := false
	for _, r := range results {
		names := make([]string, len(r.Ingredients))
		for i, ing := range r.Ingredients {
			names[i] = ing.Name
		}
		combined := strings.Join(names, ", ")
		if strings.Contains(combined, "Charred Skeever Hide") && strings.Contains(combined, "Eye of Sabre Cat") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected Charred Skeever Hide + Eye of Sabre Cat in results")
	}
}

func TestSearchPoisonType(t *testing.T) {
	pt := PotionTypePoison
	criteria := SearchCriteria{
		WantEffects: []string{"Damage Health"},
		Type:        &pt,
	}

	results := Search(criteria)
	if len(results) == 0 {
		t.Fatal("expected at least one poison result with Damage Health")
	}

	for _, r := range results {
		if r.Type != PotionTypePoison {
			t.Errorf("expected all results to be Poison, got %v", r.Type)
		}
		hasEffect := false
		for _, eff := range r.Effects {
			if eff == "Damage Health" {
				hasEffect = true
			}
		}
		if !hasEffect {
			t.Error("result missing Damage Health effect")
		}
	}
}

func TestSearchSortEffectsDesc(t *testing.T) {
	pt := PotionTypePotion
	criteria := SearchCriteria{
		Type:   &pt,
		SortBy: SortEffectsDesc,
	}

	results := Search(criteria)
	if len(results) < 2 {
		t.Fatal("expected multiple results")
	}

	for i := 1; i < len(results); i++ {
		if len(results[i].Effects) > len(results[i-1].Effects) {
			t.Errorf("results not sorted: result %d has %d effects > result %d has %d effects",
				i, len(results[i].Effects), i-1, len(results[i-1].Effects))
			break
		}
	}
}

func TestSearchNoResults(t *testing.T) {
	pt := PotionTypePotion
	criteria := SearchCriteria{
		WantEffects: []string{"Damage Health"}, // harmful effect can't appear in a potion
		Type:        &pt,
	}

	results := Search(criteria)
	if len(results) != 0 {
		t.Errorf("expected 0 results for Damage Health potion, got %d", len(results))
	}
}

func TestSearchWithInventory(t *testing.T) {
	inventory := []string{"Charred Skeever Hide", "Eye of Sabre Cat", "Wheat", "Bear Claws"}
	pt := PotionTypePotion
	criteria := SearchCriteria{
		WantEffects: []string{"Restore Health", "Restore Stamina"},
		Type:        &pt,
	}

	results := SearchWithInventory(criteria, inventory)
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}

	// Verify all results only use inventory ingredients.
	invSet := make(map[string]bool)
	for _, name := range inventory {
		invSet[strings.ToLower(name)] = true
	}
	for _, r := range results {
		for _, ing := range r.Ingredients {
			if !invSet[strings.ToLower(ing.Name)] {
				t.Errorf("result contains non-inventory ingredient: %s", ing.Name)
			}
		}
	}
}

func TestSearchWithInventoryEmpty(t *testing.T) {
	results := SearchWithInventory(SearchCriteria{}, []string{})
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty inventory, got %d", len(results))
	}
}

func TestSearchWithInventoryCaseInsensitive(t *testing.T) {
	inventory := []string{"charred skeever hide", "EYE OF SABRE CAT"}
	pt := PotionTypePotion
	criteria := SearchCriteria{Type: &pt}

	results := SearchWithInventory(criteria, inventory)
	if len(results) == 0 {
		t.Error("expected results with case-insensitive inventory matching")
	}
}
