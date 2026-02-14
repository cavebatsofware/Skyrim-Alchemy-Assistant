package alchemy

// EffectType classifies an effect as beneficial or harmful.
type EffectType int

const (
	EffectBeneficial EffectType = iota
	EffectHarmful
)

// Ingredient represents a Skyrim alchemy ingredient.
type Ingredient struct {
	Name    string
	Effects [4]string
	Weight  float64
	DLC     string // "", "Dawnguard", "Dragonborn", "Hearthfire"
}

// PotionType classifies a potion result.
type PotionType int

const (
	PotionTypePotion PotionType = iota // All effects beneficial
	PotionTypePoison                   // All effects harmful
	PotionTypeMixed                    // Mix of beneficial and harmful
)

func (pt PotionType) String() string {
	switch pt {
	case PotionTypePotion:
		return "Potion"
	case PotionTypePoison:
		return "Poison"
	case PotionTypeMixed:
		return "Mixed"
	default:
		return "Unknown"
	}
}

// PotionResult represents the output of combining ingredients.
type PotionResult struct {
	Ingredients []Ingredient
	Effects     []string
	Type        PotionType
}
