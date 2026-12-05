package model

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
)

type Garment struct {
	ID              int64     `json:"id"`
	Name            string    `json:"name"`
	Dynasty         string    `json:"dynasty"`
	Ethnic          string    `json:"ethnic"`
	Craft           string    `json:"craft"`
	Material        string    `json:"material"`
	Pattern         string    `json:"pattern"`
	CulturalMeaning string    `json:"cultural_meaning"`
	Province        string    `json:"province"`
	Description     string    `json:"description"`
	ImageURL        string    `json:"image_url"`
	ModelURL        string    `json:"model_url"`
	ModelID         *int64    `json:"model_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type GarmentQueryParams struct {
	Page         int
	Limit        int
	Search       string
	Dynasty      string
	Ethnic       string
	Craft        string
	CraftKeyword string
	CraftTag     string
}

type GarmentFacets struct {
	Dynasties []string `json:"dynasties"`
	Ethnics   []string `json:"ethnics"`
	Crafts    []string `json:"crafts"`
}

type GarmentStore struct {
	db *sql.DB
}

func NewGarmentStore(db *sql.DB) *GarmentStore {
	return &GarmentStore{db: db}
}

func (s *GarmentStore) ListFacets(ctx context.Context) (GarmentFacets, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT COALESCE(dynasty, ''), COALESCE(ethnic, ''), COALESCE(craft, '') FROM garments`)
	if err != nil {
		return GarmentFacets{}, err
	}
	defer rows.Close()

	dynasties, ethnics, crafts := map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}
	for rows.Next() {
		var dynasty, ethnic, craftField string
		if err := rows.Scan(&dynasty, &ethnic, &craftField); err != nil {
			return GarmentFacets{}, err
		}
		if strings.TrimSpace(dynasty) != "" {
			dynasties[dynasty] = struct{}{}
		}
		if strings.TrimSpace(ethnic) != "" {
			ethnics[ethnic] = struct{}{}
		}
		for _, craft := range SplitCrafts(craftField) {
			crafts[craft] = struct{}{}
		}
	}
	if err := rows.Err(); err != nil {
		return GarmentFacets{}, err
	}

	return GarmentFacets{Dynasties: sortedFacetValues(dynasties), Ethnics: sortedFacetValues(ethnics), Crafts: sortedFacetValues(crafts)}, nil
}

func sortedFacetValues(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	slices.Sort(result)
	return result
}

func (s *GarmentStore) List(ctx context.Context, params GarmentQueryParams) ([]Garment, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if params.Search != "" {
		where = append(where, "(name LIKE ? OR description LIKE ? OR craft LIKE ? OR ethnic LIKE ?)")
		s := "%" + params.Search + "%"
		args = append(args, s, s, s, s)
	}
	if params.Dynasty != "" {
		where = append(where, "dynasty = ?")
		args = append(args, params.Dynasty)
	}
	if params.Ethnic != "" {
		where = append(where, "ethnic = ?")
		args = append(args, params.Ethnic)
	}
	if params.Craft != "" {
		where = append(where, "craft = ?")
		args = append(args, params.Craft)
	}
	if params.CraftKeyword != "" {
		where = append(where, "instr(craft, ?) > 0")
		args = append(args, params.CraftKeyword)
	}
	if params.CraftTag != "" {
		where = append(where, CraftTagPredicate)
		args = append(args, params.CraftTag)
	}

	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM garments WHERE %s", strings.Join(where, " AND "))
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.Limit
	query := fmt.Sprintf(
		"SELECT id, name, dynasty, ethnic, craft, material, pattern, cultural_meaning, province, description, image_url, model_url, model_id, created_at, updated_at FROM garments WHERE %s ORDER BY id DESC LIMIT ? OFFSET ?",
		strings.Join(where, " AND "),
	)
	queryArgs := append(args, params.Limit, offset)

	rows, err := s.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var garments []Garment
	for rows.Next() {
		var g Garment
		if err := rows.Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Material, &g.Pattern, &g.CulturalMeaning, &g.Province, &g.Description, &g.ImageURL, &g.ModelURL, &g.ModelID, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, 0, err
		}
		garments = append(garments, g)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	if garments == nil {
		garments = []Garment{}
	}

	return garments, total, nil
}

func (s *GarmentStore) GetByID(id int64) (*Garment, error) {
	g := &Garment{}
	err := s.db.QueryRow(
		`SELECT id, name, dynasty, ethnic, craft, material, pattern, cultural_meaning, province, description, image_url, model_url, model_id, created_at, updated_at FROM garments WHERE id = ?`,
		id,
	).Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Material, &g.Pattern, &g.CulturalMeaning, &g.Province, &g.Description, &g.ImageURL, &g.ModelURL, &g.ModelID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (s *GarmentStore) Create(g *Garment) (int64, error) {
	result, err := s.db.Exec(
		`INSERT INTO garments (name, dynasty, ethnic, craft, material, pattern, cultural_meaning, province, description, image_url, model_url, model_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Name, g.Dynasty, g.Ethnic, g.Craft, g.Material, g.Pattern, g.CulturalMeaning, g.Province, g.Description, g.ImageURL, g.ModelURL, g.ModelID,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *GarmentStore) Update(id int64, g *Garment) error {
	_, err := s.db.Exec(
		`UPDATE garments SET name=?, dynasty=?, ethnic=?, craft=?, material=?, pattern=?, cultural_meaning=?, province=?, description=?, image_url=?, model_url=?, model_id=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		g.Name, g.Dynasty, g.Ethnic, g.Craft, g.Material, g.Pattern, g.CulturalMeaning, g.Province, g.Description, g.ImageURL, g.ModelURL, g.ModelID, id,
	)
	return err
}

func (s *GarmentStore) UpdateModelID(id int64, modelID *int64) error {
	_, err := s.db.Exec("UPDATE garments SET model_id=?, updated_at=CURRENT_TIMESTAMP WHERE id=?", modelID, id)
	return err
}

func (s *GarmentStore) Delete(id int64) error {
	_, err := s.db.Exec("DELETE FROM garments WHERE id=?", id)
	return err
}

func (s *GarmentStore) GetByEthnicAndCraft(ethnic, craft string, excludeID int64) ([]Garment, error) {
	rows, err := s.db.Query(
		`SELECT id, name, dynasty, ethnic, craft, material, pattern, cultural_meaning, province, description, image_url, model_url, model_id, created_at, updated_at FROM garments WHERE id != ? AND (ethnic = ? OR craft = ?) ORDER BY CASE WHEN ethnic = ? AND craft = ? THEN 2 WHEN ethnic = ? OR craft = ? THEN 1 ELSE 0 END DESC, id DESC LIMIT 4`,
		excludeID, ethnic, craft, ethnic, craft, ethnic, craft,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var garments []Garment
	for rows.Next() {
		var g Garment
		if err := rows.Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Material, &g.Pattern, &g.CulturalMeaning, &g.Province, &g.Description, &g.ImageURL, &g.ModelURL, &g.ModelID, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		garments = append(garments, g)
	}
	if garments == nil {
		garments = []Garment{}
	}
	return garments, nil
}

func (s *GarmentStore) GetRandomForDaily() (*Garment, error) {
	g := &Garment{}
	err := s.db.QueryRow(
		`SELECT id, name, dynasty, ethnic, craft, material, pattern, cultural_meaning, province, description, image_url, model_url, model_id, created_at, updated_at
		FROM garments
		ORDER BY CASE WHEN model_id > 0 OR TRIM(model_url) <> '' THEN 0 ELSE 1 END, RANDOM()
		LIMIT 1`,
	).Scan(&g.ID, &g.Name, &g.Dynasty, &g.Ethnic, &g.Craft, &g.Material, &g.Pattern, &g.CulturalMeaning, &g.Province, &g.Description, &g.ImageURL, &g.ModelURL, &g.ModelID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (s *GarmentStore) Count() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM garments").Scan(&count)
	return count, err
}

func (s *GarmentStore) CountDistinctEthnics() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(DISTINCT ethnic) FROM garments WHERE ethnic != ''").Scan(&count)
	return count, err
}

func (s *GarmentStore) CountDistinctCrafts() (int, error) {
	rows, err := s.db.Query("SELECT craft FROM garments WHERE craft != ''")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	counts, err := CountCraftRows(rows)
	return len(counts), err
}

func (s *GarmentStore) CountDistinctProvinces() (int, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(DISTINCT province) FROM garments WHERE province != ''").Scan(&count)
	return count, err
}
