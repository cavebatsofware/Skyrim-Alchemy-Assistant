package alchemy

// EffectTypes maps every effect name to its classification.
var EffectTypes = map[string]EffectType{
	// Beneficial effects (35)
	"Restore Health":       EffectBeneficial,
	"Restore Stamina":      EffectBeneficial,
	"Restore Magicka":      EffectBeneficial,
	"Fortify Health":       EffectBeneficial,
	"Fortify Stamina":      EffectBeneficial,
	"Fortify Magicka":      EffectBeneficial,
	"Fortify One-Handed":   EffectBeneficial,
	"Fortify Two-Handed":   EffectBeneficial,
	"Fortify Marksman":     EffectBeneficial,
	"Fortify Block":        EffectBeneficial,
	"Fortify Heavy Armor":  EffectBeneficial,
	"Fortify Light Armor":  EffectBeneficial,
	"Fortify Smithing":     EffectBeneficial,
	"Fortify Enchanting":   EffectBeneficial,
	"Fortify Alteration":   EffectBeneficial,
	"Fortify Conjuration":  EffectBeneficial,
	"Fortify Destruction":  EffectBeneficial,
	"Fortify Illusion":     EffectBeneficial,
	"Fortify Restoration":  EffectBeneficial,
	"Fortify Sneak":        EffectBeneficial,
	"Fortify Lockpicking":  EffectBeneficial,
	"Fortify Pickpocket":   EffectBeneficial,
	"Fortify Barter":       EffectBeneficial,
	"Fortify Carry Weight": EffectBeneficial,
	"Regenerate Health":    EffectBeneficial,
	"Regenerate Stamina":   EffectBeneficial,
	"Regenerate Magicka":   EffectBeneficial,
	"Resist Fire":          EffectBeneficial,
	"Resist Frost":         EffectBeneficial,
	"Resist Shock":         EffectBeneficial,
	"Resist Magic":         EffectBeneficial,
	"Resist Poison":        EffectBeneficial,
	"Cure Disease":         EffectBeneficial,
	"Waterbreathing":       EffectBeneficial,
	"Invisibility":         EffectBeneficial,

	// Harmful effects (21)
	"Damage Health":              EffectHarmful,
	"Damage Stamina":             EffectHarmful,
	"Damage Magicka":             EffectHarmful,
	"Damage Stamina Regen":       EffectHarmful,
	"Damage Magicka Regen":       EffectHarmful,
	"Ravage Health":              EffectHarmful,
	"Ravage Stamina":             EffectHarmful,
	"Ravage Magicka":             EffectHarmful,
	"Lingering Damage Health":    EffectHarmful,
	"Lingering Damage Stamina":   EffectHarmful,
	"Lingering Damage Magicka":   EffectHarmful,
	"Weakness to Fire":           EffectHarmful,
	"Weakness to Frost":          EffectHarmful,
	"Weakness to Shock":          EffectHarmful,
	"Weakness to Poison":         EffectHarmful,
	"Weakness to Magic":          EffectHarmful,
	"Slow":                       EffectHarmful,
	"Fear":                       EffectHarmful,
	"Frenzy":                     EffectHarmful,
	"Paralysis":                  EffectHarmful,
}

func IsBeneficial(effect string) bool {
	return EffectTypes[effect] == EffectBeneficial
}

func IsHarmful(effect string) bool {
	return EffectTypes[effect] == EffectHarmful
}
