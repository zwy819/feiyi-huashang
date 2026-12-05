package model

import (
	"database/sql"
	"database/sql/driver"
	"slices"
	"sort"
	"strings"

	"modernc.org/sqlite"
)

const CraftTagPredicate = "has_craft(craft, ?) = 1"

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("has_craft", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		field, _ := args[0].(string)
		craft, _ := args[1].(string)
		if slices.Contains(SplitCrafts(field), craft) {
			return int64(1), nil
		}
		return int64(0), nil
	})
}

type CraftCount struct {
	Craft string `json:"craft"`
	Count int    `json:"count"`
}

func SplitCrafts(field string) []string {
	parts := strings.FieldsFunc(field, func(r rune) bool {
		return strings.ContainsRune("+＋、/／", r)
	})
	crafts := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		craft := strings.TrimSpace(part)
		if _, exists := seen[craft]; craft == "" || exists {
			continue
		}
		seen[craft] = struct{}{}
		crafts = append(crafts, craft)
	}
	return crafts
}

// CountCraftRows expects one craft field per garment. The caller closes rows.
func CountCraftRows(rows *sql.Rows) ([]CraftCount, error) {
	counts := make(map[string]int)
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			return nil, err
		}
		for _, craft := range SplitCrafts(field) {
			counts[craft]++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	items := make([]CraftCount, 0, len(counts))
	for craft, count := range counts {
		items = append(items, CraftCount{Craft: craft, Count: count})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Craft < items[j].Craft
	})
	return items, nil
}
