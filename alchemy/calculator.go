package alchemy

import (
	"fmt"
	"sort"
)

// Combine computes the resulting potion from 2-3 ingredients.
func Combine(ingredients ...Ingredient) (*PotionResult, error) {
	if len(ingredients) < 2 || len(ingredients) > 3 {
		return nil, fmt.Errorf("must provide 2 or 3 ingredients, got %d", len(ingredients))
	}

	effectSet := make(map[string]bool)

	// Compute pairwise intersections for all pairs.
	for i := 0; i < len(ingredients); i++ {
		for j := i + 1; j < len(ingredients); j++ {
			for _, eff := range pairwiseIntersection(ingredients[i], ingredients[j]) {
				effectSet[eff] = true
			}
		}
	}

	effects := make([]string, 0, len(effectSet))
	for eff := range effectSet {
		effects = append(effects, eff)
	}
	sort.Strings(effects)

	return &PotionResult{
		Ingredients: ingredients,
		Effects:     effects,
		Type:        classifyPotion(effects),
	}, nil
}

// pairwiseIntersection returns the effects shared by both ingredients.
func pairwiseIntersection(a, b Ingredient) []string {
	set := make(map[string]bool, 4)
	for _, eff := range a.Effects {
		set[eff] = true
	}
	var common []string
	for _, eff := range b.Effects {
		if set[eff] {
			common = append(common, eff)
		}
	}
	return common
}

// classifyPotion determines if a set of effects is all beneficial, all harmful, or mixed.
func classifyPotion(effects []string) PotionType {
	if len(effects) == 0 {
		return PotionTypeMixed
	}

	hasBeneficial := false
	hasHarmful := false
	for _, eff := range effects {
		if IsHarmful(eff) {
			hasHarmful = true
		} else {
			hasBeneficial = true
		}
	}

	switch {
	case hasBeneficial && hasHarmful:
		return PotionTypeMixed
	case hasHarmful:
		return PotionTypePoison
	default:
		return PotionTypePotion
	}
}
