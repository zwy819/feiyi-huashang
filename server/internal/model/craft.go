package model

import (
	"database/sql"
	"slices"
	"sort"
	"strings"
)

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
func CountCraftRows(rows *sql.Rows, requiredCraft string) ([]CraftCount, error) {
	counts := make(map[string]int)
	for rows.Next() {
		var field string
		if err := rows.Scan(&field); err != nil {
			return nil, err
		}
		crafts := SplitCrafts(field)
		if requiredCraft != "" && !slices.Contains(crafts, requiredCraft) {
			continue
		}
		for _, craft := range crafts {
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
