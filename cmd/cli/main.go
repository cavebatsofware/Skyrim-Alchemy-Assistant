package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cavebat71/skyrim-potions/alchemy"
	"github.com/cavebat71/skyrim-potions/format"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "skyrim-potions",
	Short: "Skyrim Potion Calculator",
	Long:  "Calculate potion and poison effects from ingredient combinations in Skyrim.",
}

var combineCmd = &cobra.Command{
	Use:   "combine <ingredient1> <ingredient2> [ingredient3]",
	Short: "Combine 2-3 ingredients to compute potion effects",
	Args:  cobra.RangeArgs(2, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		ingredients := make([]alchemy.Ingredient, len(args))
		for i, name := range args {
			ing, ok := alchemy.FindIngredient(name)
			if !ok {
				return fmt.Errorf("ingredient not found: %q", name)
			}
			ingredients[i] = *ing
		}

		result, err := alchemy.Combine(ingredients...)
		if err != nil {
			return err
		}

		fmt.Print(format.FormatPotionResult(result))
		return nil
	},
}

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for ingredient combinations matching criteria",
	RunE: func(cmd *cobra.Command, args []string) error {
		wantStr, _ := cmd.Flags().GetString("want")
		typeStr, _ := cmd.Flags().GetString("type")
		sortStr, _ := cmd.Flags().GetString("sort")
		limit, _ := cmd.Flags().GetInt("limit")
		inventoryFile, _ := cmd.Flags().GetString("inventory")

		criteria := alchemy.SearchCriteria{}

		if wantStr != "" {
			parts := strings.Split(wantStr, ",")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			criteria.WantEffects = parts
		}

		if typeStr != "" {
			switch strings.ToLower(typeStr) {
			case "potion":
				pt := alchemy.PotionTypePotion
				criteria.Type = &pt
			case "poison":
				pt := alchemy.PotionTypePoison
				criteria.Type = &pt
			default:
				return fmt.Errorf("invalid type %q: use \"potion\" or \"poison\"", typeStr)
			}
		}

		if sortStr == "effects-desc" {
			criteria.SortBy = alchemy.SortEffectsDesc
		}

		var results []alchemy.PotionResult
		if inventoryFile != "" {
			inventory, err := readInventoryCSV(inventoryFile)
			if err != nil {
				return fmt.Errorf("read inventory: %w", err)
			}
			results = alchemy.SearchWithInventory(criteria, inventory)
		} else {
			results = alchemy.Search(criteria)
		}
		fmt.Print(format.FormatSearchResults(results, limit))
		return nil
	},
}

var listCmd = &cobra.Command{
	Use:   "list <ingredients|effects>",
	Short: "List all ingredients or effects",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		switch strings.ToLower(args[0]) {
		case "ingredients":
			fmt.Print(format.FormatIngredientList(alchemy.AllIngredients))
		case "effects":
			fmt.Print(format.FormatEffectList())
		default:
			return fmt.Errorf("unknown list type %q: use \"ingredients\" or \"effects\"", args[0])
		}
		return nil
	},
}

var infoCmd = &cobra.Command{
	Use:   "info <ingredient>",
	Short: "Show detailed information about an ingredient",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ing, ok := alchemy.FindIngredient(args[0])
		if !ok {
			return fmt.Errorf("ingredient not found: %q", args[0])
		}
		fmt.Print(format.FormatIngredientInfo(ing))
		return nil
	},
}

func init() {
	searchCmd.Flags().String("want", "", "comma-separated list of desired effects")
	searchCmd.Flags().String("type", "", "filter by type: potion or poison")
	searchCmd.Flags().String("sort", "", "sort results: effects-desc")
	searchCmd.Flags().Int("limit", 0, "limit number of results (0 = no limit)")
	searchCmd.Flags().StringP("inventory", "i", "", "CSV file with inventory (Ingredient,Count); use - for stdin")

	rootCmd.AddCommand(combineCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(infoCmd)
}

// readInventoryCSV reads ingredient names from a CSV file or stdin ("-").
// Expects a header row (Ingredient,Count) followed by data rows.
func readInventoryCSV(path string) ([]string, error) {
	var r io.Reader
	if path == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}

	cr := csv.NewReader(r)
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse CSV: %w", err)
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("CSV has no data rows")
	}

	// Skip header row, extract ingredient names from first column.
	var names []string
	for _, row := range records[1:] {
		if len(row) > 0 && row[0] != "" {
			names = append(names, row[0])
		}
	}
	return names, nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
