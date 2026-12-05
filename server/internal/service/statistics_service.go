package service

import (
	"database/sql"
	"sort"
	"strings"

	"nonlegacy-garment-3d/server/internal/model"
)

type StatisticsService struct {
	db            *sql.DB
	garmentStore  *model.GarmentStore
	favoriteStore *model.FavoriteStore
}

func NewStatisticsService(db *sql.DB, garmentStore *model.GarmentStore, favoriteStore *model.FavoriteStore) *StatisticsService {
	return &StatisticsService{db: db, garmentStore: garmentStore, favoriteStore: favoriteStore}
}

type GeoItem struct {
	Province string `json:"province"`
	Count    int    `json:"count"`
}

type CraftFlowItem struct {
	Craft string `json:"craft"`
	Count int    `json:"count"`
}

type OverviewStats struct {
	TotalGarments  int `json:"totalGarments"`
	TotalEthnics   int `json:"totalEthnics"`
	TotalCrafts    int `json:"totalCrafts"`
	TotalProvinces int `json:"totalProvinces"`
}

// SankeyNode 桑基图节点
type SankeyNode struct {
	Name string `json:"name"`
}

// SankeyLink 桑基图连接
type SankeyLink struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Value  int    `json:"value"`
}

// SankeyData 桑基图完整数据
type SankeyData struct {
	Nodes []SankeyNode `json:"nodes"`
	Links []SankeyLink `json:"links"`
	Paths []CraftPath  `json:"paths"`
}

type craftPathKey struct {
	Dynasty string `json:"dynasty"`
	Ethnic  string `json:"ethnic"`
	Craft   string `json:"craft"`
}

type CraftPath struct {
	craftPathKey
	Count int `json:"count"`
}

func (s *StatisticsService) GetGeoDistribution() ([]GeoItem, error) {
	rows, err := s.db.Query(
		"SELECT province, COUNT(*) as count FROM garments WHERE province != '' GROUP BY province ORDER BY count DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []GeoItem
	for rows.Next() {
		var item GeoItem
		if err := rows.Scan(&item.Province, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []GeoItem{}
	}
	return items, nil
}

func (s *StatisticsService) GetCraftFlow() ([]CraftFlowItem, error) {
	rows, err := s.db.Query(
		"SELECT craft, COUNT(*) as count FROM garments WHERE craft != '' GROUP BY craft ORDER BY count DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CraftFlowItem
	for rows.Next() {
		var item CraftFlowItem
		if err := rows.Scan(&item.Craft, &item.Count); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []CraftFlowItem{}
	}
	return items, nil
}

func (s *StatisticsService) GetOverview() (*OverviewStats, error) {
	stats := &OverviewStats{}

	var err error
	stats.TotalGarments, err = s.garmentStore.Count()
	if err != nil {
		return nil, err
	}
	stats.TotalEthnics, err = s.garmentStore.CountDistinctEthnics()
	if err != nil {
		return nil, err
	}
	stats.TotalCrafts, err = s.garmentStore.CountDistinctCrafts()
	if err != nil {
		return nil, err
	}
	stats.TotalProvinces, err = s.garmentStore.CountDistinctProvinces()
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// GetSankeyData 构建 朝代→民族→工艺 三层桑基图数据
func (s *StatisticsService) GetSankeyData() (*SankeyData, error) {
	rows, err := s.db.Query(
		"SELECT dynasty, ethnic, craft FROM garments WHERE dynasty != '' AND ethnic != '' AND craft != ''",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type linkKey struct {
		Source string
		Target string
	}
	nodeSet := make(map[string]struct{})
	dynastyToEthnic := make(map[linkKey]int)
	ethnicToCraft := make(map[linkKey]int)
	pathCounts := make(map[craftPathKey]int)
	for rows.Next() {
		var dynasty, ethnic, craftField string
		if err := rows.Scan(&dynasty, &ethnic, &craftField); err != nil {
			return nil, err
		}
		nodeSet[dynasty] = struct{}{}
		nodeSet[ethnic] = struct{}{}
		seenCrafts := make(map[string]struct{})
		for _, craft := range splitCrafts(craftField) {
			nodeSet[craft] = struct{}{}
			dynastyToEthnic[linkKey{dynasty, ethnic}]++
			ethnicToCraft[linkKey{ethnic, craft}]++
			if _, seen := seenCrafts[craft]; !seen && strings.TrimSpace(craft) != "" {
				pathCounts[craftPathKey{dynasty, ethnic, craft}]++
				seenCrafts[craft] = struct{}{}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	nodes := make([]SankeyNode, 0, len(nodeSet))
	for name := range nodeSet {
		nodes = append(nodes, SankeyNode{Name: name})
	}

	// 构建 links
	links := make([]SankeyLink, 0, len(dynastyToEthnic)+len(ethnicToCraft))
	for k, v := range dynastyToEthnic {
		links = append(links, SankeyLink{Source: k.Source, Target: k.Target, Value: v})
	}
	for k, v := range ethnicToCraft {
		links = append(links, SankeyLink{Source: k.Source, Target: k.Target, Value: v})
	}

	paths := make([]CraftPath, 0, len(pathCounts))
	for path, count := range pathCounts {
		paths = append(paths, CraftPath{craftPathKey: path, Count: count})
	}
	sort.Slice(paths, func(i, j int) bool {
		left, right := paths[i], paths[j]
		if left.Dynasty != right.Dynasty {
			return left.Dynasty < right.Dynasty
		}
		if left.Ethnic != right.Ethnic {
			return left.Ethnic < right.Ethnic
		}
		return left.Craft < right.Craft
	})
	return &SankeyData{Nodes: nodes, Links: links, Paths: paths}, nil
}

// splitCrafts 拆分复合工艺字符串
func splitCrafts(craft string) []string {
	parts := strings.Split(craft, "+")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return []string{craft}
	}
	return result
}
