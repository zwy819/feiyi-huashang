package ai

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"nonlegacy-garment-3d/server/internal/model"
)

type FilterSet struct {
	Ethnic   string
	Province string
	Craft    string
	Dynasty  string
}

func (f FilterSet) Empty() bool {
	return f.Ethnic == "" && f.Province == "" && f.Craft == "" && f.Dynasty == ""
}

func (f FilterSet) Summary() string {
	var parts []string
	if f.Ethnic != "" {
		parts = append(parts, "民族="+f.Ethnic)
	}
	if f.Province != "" {
		parts = append(parts, "省份="+f.Province)
	}
	if f.Craft != "" {
		parts = append(parts, "工艺="+f.Craft)
	}
	if f.Dynasty != "" {
		parts = append(parts, "朝代="+f.Dynasty)
	}
	return strings.Join(parts, "，")
}

type GarmentBrief struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Dynasty  string `json:"dynasty"`
	Ethnic   string `json:"ethnic"`
	Craft    string `json:"craft"`
	Province string `json:"province"`
	ModelID  *int64 `json:"model_id,omitempty"`
}

type StatsItem struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

const statisticsRankLimit = 8

type Toolbox struct {
	db              *sql.DB
	garmentStore    *model.GarmentStore
	annotationStore *model.AnnotationStore
}

func NewToolbox(db *sql.DB, garmentStore *model.GarmentStore, annotationStore *model.AnnotationStore) *Toolbox {
	return &Toolbox{db: db, garmentStore: garmentStore, annotationStore: annotationStore}
}

// ExtractFilters matches explicit ethnic/province/craft/dynasty words in the
// question against values that actually exist in the collection. This keeps
// SQL filtering grounded and avoids inventing categories the model might know.
func (t *Toolbox) ExtractFilters(ctx context.Context, query string) (FilterSet, error) {
	filters := FilterSet{}
	dimensions := []struct {
		column string
		target *string
	}{
		{"ethnic", &filters.Ethnic},
		{"province", &filters.Province},
		{"craft", &filters.Craft},
		{"dynasty", &filters.Dynasty},
	}
	for _, dim := range dimensions {
		rows, err := t.db.QueryContext(ctx, fmt.Sprintf(`SELECT DISTINCT %s FROM garments WHERE %s != ''`, dim.column, dim.column))
		if err != nil {
			return filters, err
		}
		for rows.Next() {
			var value string
			if err := rows.Scan(&value); err != nil {
				rows.Close()
				return filters, err
			}
			parts := []string{value}
			if dim.column == "craft" {
				parts = model.SplitCrafts(value)
			}
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if part == "" || !matchesDimension(query, dim.column, part) {
					continue
				}
				if len([]rune(part)) > len([]rune(*dim.target)) {
					*dim.target = part
				}
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return filters, err
		}
		rows.Close()
	}
	return filters, nil
}

func (t *Toolbox) FindGarmentByName(ctx context.Context, query string, earlierQuestions ...string) (*GarmentBrief, error) {
	rows, err := t.db.QueryContext(ctx, `SELECT id, name, dynasty, ethnic, craft, province, model_id FROM garments ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var best *GarmentBrief
	earlierMatches := make([]struct {
		garment *GarmentBrief
		count   int
	}, len(earlierQuestions))
	for rows.Next() {
		var g GarmentBrief
		if err := rows.Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Province, &g.ModelID); err != nil {
			return nil, err
		}
		if g.Name == "" {
			continue
		}
		if strings.Contains(query, g.Name) {
			if best == nil || len([]rune(g.Name)) > len([]rune(best.Name)) {
				best = &g
			}
		}
		if best == nil {
			for i, question := range earlierQuestions {
				if strings.Contains(question, g.Name) {
					earlierMatches[i].garment = &g
					earlierMatches[i].count++
				}
			}
		}
	}
	if err := rows.Err(); err != nil || best != nil {
		return best, err
	}
	for _, match := range earlierMatches {
		switch match.count {
		case 1:
			return match.garment, nil
		case 0:
			continue
		default:
			return nil, nil
		}
	}
	return nil, nil
}

func (t *Toolbox) SearchGarments(ctx context.Context, filters FilterSet, name string, limit int) ([]GarmentBrief, error) {
	if limit <= 0 || limit > 12 {
		limit = 8
	}
	where, args := garmentWhere(filters, name)
	args = append(args, limit)
	query := `SELECT id, name, dynasty, ethnic, craft, province, model_id FROM garments
		WHERE ` + strings.Join(where, " AND ") + ` ORDER BY id DESC LIMIT ?`
	rows, err := t.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]GarmentBrief, 0, limit)
	for rows.Next() {
		var g GarmentBrief
		if err := rows.Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Province, &g.ModelID); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func garmentWhere(filters FilterSet, name string) ([]string, []any) {
	where := []string{"1=1"}
	args := []any{}
	if filters.Ethnic != "" {
		where = append(where, "ethnic = ?")
		args = append(args, filters.Ethnic)
	}
	if filters.Province != "" {
		where = append(where, "province = ?")
		args = append(args, filters.Province)
	}
	if filters.Craft != "" {
		where = append(where, model.CraftTagPredicate)
		args = append(args, filters.Craft)
	}
	if filters.Dynasty != "" {
		where = append(where, "dynasty = ?")
		args = append(args, filters.Dynasty)
	}
	if name != "" {
		where = append(where, "(name LIKE ? OR description LIKE ? OR pattern LIKE ?)")
		like := "%" + name + "%"
		args = append(args, like, like, like)
	}
	return where, args
}

func (t *Toolbox) GetGarment(ctx context.Context, id int64) (*model.Garment, error) {
	return t.garmentStore.GetByID(id)
}

func (t *Toolbox) GetAnnotations(ctx context.Context, garmentID int64) ([]model.Annotation, error) {
	return t.annotationStore.ListByGarment(garmentID)
}

func (t *Toolbox) GetStatistics(ctx context.Context, dimension string, filters FilterSet) ([]StatsItem, error) {
	if dimension == "craft" {
		counts, err := t.craftCounts(ctx, filters)
		if err != nil {
			return nil, err
		}
		items := make([]StatsItem, 0, len(counts))
		for i, item := range counts {
			if i >= statisticsRankLimit && item.Count != counts[statisticsRankLimit-1].Count {
				break
			}
			items = append(items, StatsItem{Label: item.Craft, Count: item.Count})
		}
		return items, nil
	}
	column := ""
	switch dimension {
	case "province", "ethnic", "dynasty":
		column = dimension
	default:
		return nil, fmt.Errorf("unsupported statistics dimension %q", dimension)
	}
	where, args := garmentWhere(filters, "")
	where = append(where, column+" != ''")
	args = append(args, statisticsRankLimit)
	rows, err := t.db.QueryContext(ctx, fmt.Sprintf(`
		WITH ranked AS (
			SELECT %s AS label, COUNT(*) AS n, RANK() OVER (ORDER BY COUNT(*) DESC) AS position
			FROM garments WHERE %s GROUP BY %s
		)
		SELECT label, n FROM ranked WHERE position <= ? ORDER BY n DESC, label ASC`, column, strings.Join(where, " AND "), column), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]StatsItem, 0, statisticsRankLimit)
	for rows.Next() {
		var item StatsItem
		if err := rows.Scan(&item.Label, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (t *Toolbox) CountStatistics(ctx context.Context, dimension string, filters FilterSet) (int, error) {
	if dimension == "craft" {
		counts, err := t.craftCounts(ctx, filters)
		return len(counts), err
	}
	where, args := garmentWhere(filters, "")
	expression := "COUNT(*)"
	switch dimension {
	case "garment":
	case "province", "ethnic", "dynasty":
		expression = fmt.Sprintf("COUNT(DISTINCT %s)", dimension)
		where = append(where, dimension+" != ''")
	default:
		return 0, fmt.Errorf("unsupported statistics dimension %q", dimension)
	}
	var count int
	err := t.db.QueryRowContext(ctx, "SELECT "+expression+" FROM garments WHERE "+strings.Join(where, " AND "), args...).Scan(&count)
	return count, err
}

func (t *Toolbox) craftCounts(ctx context.Context, filters FilterSet) ([]model.CraftCount, error) {
	where, args := garmentWhere(filters, "")
	where = append(where, "craft != ''")
	rows, err := t.db.QueryContext(ctx, "SELECT craft FROM garments WHERE "+strings.Join(where, " AND "), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return model.CountCraftRows(rows)
}

func (t *Toolbox) StatisticsSummary(ctx context.Context, dimension, mode string, filters FilterSet) (string, error) {
	if mode == "total" {
		count, err := t.CountStatistics(ctx, dimension, filters)
		label := "本项目馆藏"
		if !filters.Empty() {
			label += "（" + filters.Summary() + "）"
		}
		return fmt.Sprintf("%s%s总数为 %d。按数据库当前记录统计。", label, dimensionLabel(dimension), count), err
	}
	if mode != "ranking" {
		return "", fmt.Errorf("unsupported statistics mode %q", mode)
	}
	items, err := t.GetStatistics(ctx, dimension, filters)
	if err != nil {
		return "", err
	}
	summary := statsSummary(dimension, items)
	if !filters.Empty() {
		summary = "筛选条件：" + filters.Summary() + "。" + summary
	}
	return summary, nil
}

func statsSummary(dimension string, items []StatsItem) string {
	label := dimensionLabel(dimension)
	if len(items) == 0 {
		return fmt.Sprintf("本项目馆藏按%s统计，暂无可排名的分类。", label)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "本项目馆藏按%s字段统计，列出前 %d 名（含并列）：", label, statisticsRankLimit)
	for start := 0; start < len(items); {
		end := start + 1
		for end < len(items) && items[end].Count == items[start].Count {
			end++
		}
		if start > 0 {
			summary.WriteString("；")
		}
		if end-start > 1 {
			summary.WriteString("并列")
		}
		fmt.Fprintf(&summary, "第 %d 名（%d 件）：%s", start+1, items[start].Count, items[start].Label)
		for _, item := range items[start+1 : end] {
			summary.WriteString("、")
			summary.WriteString(item.Label)
		}
		start = end
	}
	summary.WriteString("。")
	return summary.String()
}

func matchesDimension(query, column, value string) bool {
	if column == "dynasty" && len([]rune(value)) == 1 {
		// Avoid matching "清" inside "清晰" or "明" inside "明确".
		return containsAny(query, []string{value + "代", value + "朝", value + "制"})
	}
	return strings.Contains(query, value)
}

func (t *Toolbox) Similar(ctx context.Context, garmentID int64) ([]GarmentBrief, error) {
	g, err := t.garmentStore.GetByID(garmentID)
	if err != nil {
		return nil, err
	}
	items, err := t.garmentStore.GetByEthnicAndCraft(g.Ethnic, g.Craft, garmentID)
	if err != nil {
		return nil, err
	}
	out := make([]GarmentBrief, 0, len(items))
	for _, item := range items {
		out = append(out, GarmentBrief{
			ID: item.ID, Name: item.Name, Dynasty: item.Dynasty,
			Ethnic: item.Ethnic, Craft: item.Craft, Province: item.Province, ModelID: item.ModelID,
		})
	}
	return out, nil
}
