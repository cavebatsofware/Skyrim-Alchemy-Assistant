package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/cavebat71/skyrim-potions/alchemy"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	s := server.NewMCPServer(
		"Skyrim Alchemy Calculator",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	s.AddTool(mcp.NewTool("combine",
		mcp.WithDescription("Combine 2-3 Skyrim ingredients to calculate potion/poison effects using pairwise intersection"),
		mcp.WithArray("ingredients",
			mcp.Required(),
			mcp.Description("Array of 2-3 ingredient names"),
			mcp.WithStringItems(),
			mcp.MinItems(2),
			mcp.MaxItems(3),
		),
	), handleCombine)

	s.AddTool(mcp.NewTool("search",
		mcp.WithDescription("Search all ingredient combinations for potions/poisons matching criteria"),
		mcp.WithArray("want_effects",
			mcp.Description("Effects that must all be present in the result"),
			mcp.WithStringItems(),
		),
		mcp.WithString("type",
			mcp.Description("Filter by potion type: 'potion' (all beneficial) or 'poison' (all harmful)"),
			mcp.Enum("potion", "poison"),
		),
		mcp.WithString("sort",
			mcp.Description("Sort order"),
			mcp.Enum("effects-desc"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return (default: no limit)"),
		),
	), handleSearch)

	s.AddTool(mcp.NewTool("search_with_inventory",
		mcp.WithDescription("Search combinations using only ingredients available in the provided inventory"),
		mcp.WithArray("inventory",
			mcp.Required(),
			mcp.Description("List of ingredient names the player currently has"),
			mcp.WithStringItems(),
		),
		mcp.WithArray("want_effects",
			mcp.Description("Effects that must all be present in the result"),
			mcp.WithStringItems(),
		),
		mcp.WithString("type",
			mcp.Description("Filter by potion type: 'potion' or 'poison'"),
			mcp.Enum("potion", "poison"),
		),
		mcp.WithString("sort",
			mcp.Description("Sort order"),
			mcp.Enum("effects-desc"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of results to return"),
		),
	), handleSearchWithInventory)

	s.AddTool(mcp.NewTool("ingredient_info",
		mcp.WithDescription("Get detailed information about a specific ingredient including all 4 effects, weight, and DLC"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Ingredient name (case-insensitive)"),
		),
	), handleIngredientInfo)

	s.AddTool(mcp.NewTool("list_ingredients",
		mcp.WithDescription("List all available ingredients with their effects"),
		mcp.WithString("dlc",
			mcp.Description("Filter by DLC: 'Dawnguard', 'Dragonborn', or 'Hearthfire'"),
			mcp.Enum("Dawnguard", "Dragonborn", "Hearthfire"),
		),
	), handleListIngredients)

	s.AddTool(mcp.NewTool("list_effects",
		mcp.WithDescription("List all effects with their classification (beneficial or harmful)"),
	), handleListEffects)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func handleCombine(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	names, err := req.RequireStringSlice("ingredients")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if len(names) < 2 || len(names) > 3 {
		return mcp.NewToolResultError("must provide 2 or 3 ingredients"), nil
	}

	ingredients := make([]alchemy.Ingredient, len(names))
	for i, name := range names {
		ing, ok := alchemy.FindIngredient(name)
		if !ok {
			return mcp.NewToolResultError(fmt.Sprintf("ingredient not found: %q", name)), nil
		}
		ingredients[i] = *ing
	}

	result, err := alchemy.Combine(ingredients...)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultJSON(potionResultToJSON(result))
}

func handleSearch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	criteria := parseCriteria(req)
	results := alchemy.Search(criteria)
	results = applyLimit(results, req.GetInt("limit", 0))
	return mcp.NewToolResultJSON(searchResultsToJSON(results))
}

func handleSearchWithInventory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	inventory, err := req.RequireStringSlice("inventory")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	criteria := parseCriteria(req)
	results := alchemy.SearchWithInventory(criteria, inventory)
	results = applyLimit(results, req.GetInt("limit", 0))
	return mcp.NewToolResultJSON(searchResultsToJSON(results))
}

func handleIngredientInfo(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := req.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	ing, ok := alchemy.FindIngredient(name)
	if !ok {
		return mcp.NewToolResultError(fmt.Sprintf("ingredient not found: %q", name)), nil
	}

	return mcp.NewToolResultJSON(ingredientToJSON(ing))
}

func handleListIngredients(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dlcFilter := req.GetString("dlc", "")

	var list []map[string]any
	for _, ing := range alchemy.AllIngredients {
		if dlcFilter != "" && ing.DLC != dlcFilter {
			continue
		}
		list = append(list, ingredientToJSON(&ing))
	}

	return mcp.NewToolResultJSON(map[string]any{
		"count":       len(list),
		"ingredients": list,
	})
}

func handleListEffects(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var beneficial, harmful []string
	for name, typ := range alchemy.EffectTypes {
		if typ == alchemy.EffectBeneficial {
			beneficial = append(beneficial, name)
		} else {
			harmful = append(harmful, name)
		}
	}

	return mcp.NewToolResultJSON(map[string]any{
		"beneficial": beneficial,
		"harmful":    harmful,
	})
}

// --- helpers ---

func parseCriteria(req mcp.CallToolRequest) alchemy.SearchCriteria {
	criteria := alchemy.SearchCriteria{}

	if effects := req.GetStringSlice("want_effects", nil); len(effects) > 0 {
		criteria.WantEffects = effects
	}

	if typeStr := req.GetString("type", ""); typeStr != "" {
		switch strings.ToLower(typeStr) {
		case "potion":
			pt := alchemy.PotionTypePotion
			criteria.Type = &pt
		case "poison":
			pt := alchemy.PotionTypePoison
			criteria.Type = &pt
		}
	}

	if req.GetString("sort", "") == "effects-desc" {
		criteria.SortBy = alchemy.SortEffectsDesc
	}

	return criteria
}

func applyLimit(results []alchemy.PotionResult, limit int) []alchemy.PotionResult {
	if limit > 0 && limit < len(results) {
		return results[:limit]
	}
	return results
}

func potionResultToJSON(r *alchemy.PotionResult) map[string]any {
	names := make([]string, len(r.Ingredients))
	for i, ing := range r.Ingredients {
		names[i] = ing.Name
	}
	return map[string]any{
		"ingredients": names,
		"effects":     r.Effects,
		"type":        r.Type.String(),
	}
}

func searchResultsToJSON(results []alchemy.PotionResult) map[string]any {
	items := make([]map[string]any, len(results))
	for i := range results {
		items[i] = potionResultToJSON(&results[i])
	}
	return map[string]any{
		"count":   len(results),
		"results": items,
	}
}

func ingredientToJSON(ing *alchemy.Ingredient) map[string]any {
	effects := make([]map[string]any, 4)
	for i, eff := range ing.Effects {
		classification := "beneficial"
		if alchemy.IsHarmful(eff) {
			classification = "harmful"
		}
		effects[i] = map[string]any{
			"name":           eff,
			"classification": classification,
		}
	}
	result := map[string]any{
		"name":    ing.Name,
		"effects": effects,
		"weight":  ing.Weight,
	}
	if ing.DLC != "" {
		result["dlc"] = ing.DLC
	}
	return result
}
