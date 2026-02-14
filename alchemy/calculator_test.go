package alchemy

import (
	"slices"
	"testing"
)

func TestCombineTwoIngredients_CharredSkeyverAndEyeOfSabreCat(t *testing.T) {
	a, _ := FindIngredient("Charred Skeever Hide")
	b, _ := FindIngredient("Eye of Sabre Cat")

	result, err := Combine(*a, *b)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"Restore Health", "Restore Stamina"}
	if !slices.Equal(result.Effects, expected) {
		t.Errorf("got %v, want %v", result.Effects, expected)
	}
	if result.Type != PotionTypePotion {
		t.Errorf("got type %v, want Potion", result.Type)
	}
}

func TestCombineThreeIngredients_Poison(t *testing.T) {
	a, _ := FindIngredient("Nightshade")
	b, _ := FindIngredient("Nirnroot")
	c, _ := FindIngredient("Jarrin Root")

	result, err := Combine(*a, *b, *c)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"Damage Health", "Damage Magicka Regen", "Damage Stamina"}
	if !slices.Equal(result.Effects, expected) {
		t.Errorf("got %v, want %v", result.Effects, expected)
	}
	if result.Type != PotionTypePoison {
		t.Errorf("got type %v, want Poison", result.Type)
	}
}

func TestCombineThreeIngredients_Potion(t *testing.T) {
	a, _ := FindIngredient("Bear Claws")
	b, _ := FindIngredient("Charred Skeever Hide")
	c, _ := FindIngredient("Wheat")

	result, err := Combine(*a, *b, *c)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"Fortify Health", "Restore Health", "Restore Stamina"}
	if !slices.Equal(result.Effects, expected) {
		t.Errorf("got %v, want %v", result.Effects, expected)
	}
	if result.Type != PotionTypePotion {
		t.Errorf("got type %v, want Potion", result.Type)
	}
}

func TestCombineFourEffectPotion(t *testing.T) {
	a, _ := FindIngredient("Ash Hopper Jelly")
	b, _ := FindIngredient("Charred Skeever Hide")
	c, _ := FindIngredient("Mudcrab Chitin")

	result, err := Combine(*a, *b, *c)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"Cure Disease", "Resist Poison", "Restore Health", "Restore Stamina"}
	if !slices.Equal(result.Effects, expected) {
		t.Errorf("got %v, want %v", result.Effects, expected)
	}
	if result.Type != PotionTypePotion {
		t.Errorf("got type %v, want Potion", result.Type)
	}
}

func TestCombineNoOverlap(t *testing.T) {
	a, _ := FindIngredient("Dragon's Tongue")
	b, _ := FindIngredient("Jarrin Root")

	result, err := Combine(*a, *b)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Effects) != 0 {
		t.Errorf("expected no effects, got %v", result.Effects)
	}
}

func TestCombineInvalidCount(t *testing.T) {
	a, _ := FindIngredient("Wheat")

	_, err := Combine(*a)
	if err == nil {
		t.Error("expected error for 1 ingredient")
	}
}

func TestClassifyPotion(t *testing.T) {
	tests := []struct {
		name     string
		effects  []string
		expected PotionType
	}{
		{"all beneficial", []string{"Restore Health", "Fortify Stamina"}, PotionTypePotion},
		{"all harmful", []string{"Damage Health", "Paralysis"}, PotionTypePoison},
		{"mixed", []string{"Restore Health", "Damage Stamina"}, PotionTypeMixed},
		{"empty", []string{}, PotionTypeMixed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyPotion(tt.effects)
			if got != tt.expected {
				t.Errorf("classifyPotion(%v) = %v, want %v", tt.effects, got, tt.expected)
			}
		})
	}
}

func TestFindIngredientCaseInsensitive(t *testing.T) {
	tests := []string{
		"charred skeever hide",
		"CHARRED SKEEVER HIDE",
		"Charred Skeever Hide",
		"cHaRrEd SkEeVeR hIdE",
	}
	for _, name := range tests {
		ing, ok := FindIngredient(name)
		if !ok {
			t.Errorf("FindIngredient(%q) not found", name)
			continue
		}
		if ing.Name != "Charred Skeever Hide" {
			t.Errorf("FindIngredient(%q).Name = %q, want %q", name, ing.Name, "Charred Skeever Hide")
		}
	}
}

func TestIngredientCount(t *testing.T) {
	// The spec mentions 112 but the provided TSV has 111 entries.
	if len(AllIngredients) != 111 {
		t.Errorf("expected 111 ingredients, got %d", len(AllIngredients))
	}
}
