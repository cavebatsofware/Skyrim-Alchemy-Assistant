package alchemy

import (
	"sort"
	"strings"
)

// SortMode controls how search results are ordered.
type SortMode int

const (
	SortNone        SortMode = iota
	SortEffectsDesc          // Most effects first
)

// SearchCriteria defines filters for finding ingredient combinations.
type SearchCriteria struct {
	WantEffects []string    // All of these effects must be present
	Type        *PotionType // nil = any type
	SortBy      SortMode
}

// Search finds all 2-3 ingredient combinations matching the criteria.
func Search(criteria SearchCriteria) []PotionResult {
	return searchIngredients(AllIngredients, criteria)
}

// SearchWithInventory finds combinations using only ingredients from the provided inventory.
func SearchWithInventory(criteria SearchCriteria, inventory []string) []PotionResult {
	inventorySet := make(map[string]bool, len(inventory))
	for _, name := range inventory {
		inventorySet[strings.ToLower(name)] = true
	}

	var available []Ingredient
	for _, ing := range AllIngredients {
		if inventorySet[strings.ToLower(ing.Name)] {
			available = append(available, ing)
		}
	}

	return searchIngredients(available, criteria)
}

func searchIngredients(ingredients []Ingredient, criteria SearchCriteria) []PotionResult {
	var results []PotionResult
	n := len(ingredients)

	// All 2-ingredient combinations: C(n, 2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			result, err := Combine(ingredients[i], ingredients[j])
			if err != nil || len(result.Effects) == 0 {
				continue
			}
			if matchesCriteria(result, criteria) {
				results = append(results, *result)
			}
		}
	}

	// All 3-ingredient combinations: C(n, 3)
	// Only include a triple if it produces more effects than every
	// 2-ingredient subset — otherwise the third ingredient is redundant.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				result, err := Combine(ingredients[i], ingredients[j], ingredients[k])
				if err != nil || len(result.Effects) == 0 {
					continue
				}
				if !tripleAddsEffects(ingredients[i], ingredients[j], ingredients[k], result) {
					continue
				}
				if matchesCriteria(result, criteria) {
					results = append(results, *result)
				}
			}
		}
	}

	if criteria.SortBy == SortEffectsDesc {
		sort.Slice(results, func(i, j int) bool {
			return len(results[i].Effects) > len(results[j].Effects)
		})
	}

	return results
}

// tripleAddsEffects returns true if the 3-ingredient combo produces at least
// one effect that no 2-ingredient subset produces. If any pair already covers
// the full effect set, the third ingredient is redundant.
func tripleAddsEffects(a, b, c Ingredient, triple *PotionResult) bool {
	tripleCount := len(triple.Effects)
	pairs := [3][2]Ingredient{{a, b}, {a, c}, {b, c}}
	for _, pair := range pairs {
		pr, err := Combine(pair[0], pair[1])
		if err != nil {
			continue
		}
		if len(pr.Effects) >= tripleCount {
			return false
		}
	}
	return true
}

func matchesCriteria(result *PotionResult, criteria SearchCriteria) bool {
	if criteria.Type != nil && result.Type != *criteria.Type {
		return false
	}

	if len(criteria.WantEffects) > 0 {
		effectSet := make(map[string]bool, len(result.Effects))
		for _, eff := range result.Effects {
			effectSet[strings.ToLower(eff)] = true
		}
		for _, want := range criteria.WantEffects {
			if !effectSet[strings.ToLower(want)] {
				return false
			}
		}
	}

	return true
}
