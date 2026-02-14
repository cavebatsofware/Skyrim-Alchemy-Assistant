package format

import (
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/cavebat71/skyrim-potions/alchemy"
)

func FormatPotionResult(result *alchemy.PotionResult) string {
	var sb strings.Builder

	names := make([]string, len(result.Ingredients))
	for i, ing := range result.Ingredients {
		names[i] = ing.Name
	}
	sb.WriteString(fmt.Sprintf("Ingredients: %s\n", strings.Join(names, " + ")))

	if len(result.Effects) == 0 {
		sb.WriteString("Effects: (none — no shared effects)\n")
	} else {
		sb.WriteString(fmt.Sprintf("Effects: %s\n", strings.Join(result.Effects, ", ")))
	}

	switch result.Type {
	case alchemy.PotionTypePotion:
		sb.WriteString("Type: Potion (all beneficial)\n")
	case alchemy.PotionTypePoison:
		sb.WriteString("Type: Poison (all harmful)\n")
	case alchemy.PotionTypeMixed:
		sb.WriteString("Type: Mixed (beneficial + harmful)\n")
	}

	return sb.String()
}

func FormatSearchResults(results []alchemy.PotionResult, limit int) string {
	var sb strings.Builder

	total := len(results)
	shown := total
	if limit > 0 && limit < total {
		shown = limit
	}

	sb.WriteString(fmt.Sprintf("Found %d results", total))
	if shown < total {
		sb.WriteString(fmt.Sprintf(" (showing first %d)", shown))
	}
	sb.WriteString(":\n\n")

	for i := 0; i < shown; i++ {
		sb.WriteString(FormatPotionResult(&results[i]))
		sb.WriteString("\n")
	}

	return sb.String()
}

func FormatIngredientList(ingredients []alchemy.Ingredient) string {
	var sb strings.Builder
	w := tabwriter.NewWriter(&sb, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "NAME\tEFFECT 1\tEFFECT 2\tEFFECT 3\tEFFECT 4\tWT\tDLC")
	fmt.Fprintln(w, "----\t--------\t--------\t--------\t--------\t--\t---")

	for _, ing := range ingredients {
		dlc := ing.DLC
		if dlc == "" {
			dlc = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%.1f\t%s\n",
			ing.Name,
			ing.Effects[0], ing.Effects[1], ing.Effects[2], ing.Effects[3],
			ing.Weight, dlc,
		)
	}

	w.Flush()
	return sb.String()
}

func FormatEffectList() string {
	var sb strings.Builder
	w := tabwriter.NewWriter(&sb, 0, 0, 2, ' ', 0)

	fmt.Fprintln(w, "EFFECT\tTYPE")
	fmt.Fprintln(w, "------\t----")

	names := make([]string, 0, len(alchemy.EffectTypes))
	for name := range alchemy.EffectTypes {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		typ := "Beneficial"
		if alchemy.EffectTypes[name] == alchemy.EffectHarmful {
			typ = "Harmful"
		}
		fmt.Fprintf(w, "%s\t%s\n", name, typ)
	}

	w.Flush()
	return sb.String()
}

func FormatIngredientInfo(ing *alchemy.Ingredient) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("Name: %s\n", ing.Name))
	if ing.DLC != "" {
		sb.WriteString(fmt.Sprintf("DLC: %s\n", ing.DLC))
	}
	sb.WriteString(fmt.Sprintf("Weight: %.1f\n", ing.Weight))
	sb.WriteString("Effects:\n")
	for i, eff := range ing.Effects {
		marker := "+"
		if alchemy.IsHarmful(eff) {
			marker = "-"
		}
		sb.WriteString(fmt.Sprintf("  %d. [%s] %s\n", i+1, marker, eff))
	}
	return sb.String()
}
