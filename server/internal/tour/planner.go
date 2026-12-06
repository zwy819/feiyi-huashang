package tour

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Stop struct {
	Order           int    `json:"order"`
	GarmentID       int64  `json:"garment_id"`
	Name            string `json:"name"`
	Ethnic          string `json:"ethnic"`
	Craft           string `json:"craft"`
	Province        string `json:"province"`
	ImageURL        string `json:"image_url,omitempty"`
	AnnotationID    int64  `json:"annotation_id"`
	AnnotationTitle string `json:"annotation_title"`
	DurationMin     int    `json:"duration_min"`
	Reason          string `json:"reason"`
}

type Plan struct {
	Title        string `json:"title"`
	Minutes      int    `json:"minutes"`
	TotalMinutes int    `json:"total_minutes"`
	Stops        []Stop `json:"stops"`
}

type Visit struct {
	GarmentID    int64 `json:"garment_id"`
	AnnotationID int64 `json:"annotation_id"`
}

type ActiveRoute struct {
	Stops            []Visit `json:"stops"`
	Completed        int     `json:"completed"`
	RemainingMinutes int     `json:"remaining_minutes"`
}

const (
	maxStops       = 5
	minStopMinutes = 4
	defaultMinutes = 40
	maxMinutes     = 120
)

var (
	ErrTime          = errors.New("剩余时间不足以安排下一站（每站至少 4 分钟）")
	ErrNoMatch       = errors.New("没有符合偏好的可用馆藏热点，请调整工艺偏好或时间")
	ErrRouteChanged  = errors.New("当前路线信息已变化，请从当前路线重新发起调整")
	ErrInvalidBudget = errors.New("请提供 4 至 120 分钟的参观时间")
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

var minutesRE = regexp.MustCompile(`(-?\d+)\s*分钟`)

var interestWords = []string{
	"刺绣", "银饰", "蜡染", "织锦", "挑花", "缂丝", "扎染", "印花",
	"苗族", "藏族", "彝族", "傣族", "侗族", "壮族", "满族", "回族", "土家族", "朝鲜族",
}

func (s *Service) Plan(ctx context.Context, query string) (Plan, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		query = "我有40分钟，想看最有代表性的非遗服饰"
	}
	minutes := defaultMinutes
	if match := minutesRE.FindStringSubmatch(query); len(match) == 2 {
		var err error
		minutes, err = strconv.Atoi(match[1])
		if err != nil || minutes > maxMinutes {
			return Plan{}, ErrInvalidBudget
		}
	} else if strings.Contains(query, "半小时") {
		minutes = 30
	}
	if minutes < minStopMinutes {
		return Plan{}, ErrTime
	}
	interests := make([]string, 0, 4)
	for _, word := range interestWords {
		if strings.Contains(query, word) {
			interests = append(interests, word)
		}
	}
	return s.plan(ctx, minutes, interests, nil, nil, maxStops)
}

// PlanVisit uses explicit preferences and only returns stations the visitor can still take.
func (s *Service) PlanVisit(ctx context.Context, minutes int, interests, exclusions []string, active *ActiveRoute) (Plan, error) {
	if minutes < 0 || minutes > maxMinutes {
		return Plan{}, ErrInvalidBudget
	}
	excludeGarments := make(map[int64]bool)
	limit := maxStops
	if active != nil {
		if len(active.Stops) == 0 || len(active.Stops) > maxStops ||
			active.Completed < 0 || active.Completed >= len(active.Stops) ||
			active.RemainingMinutes < 0 || active.RemainingMinutes > maxMinutes {
			return Plan{}, ErrRouteChanged
		}
		for i, stop := range active.Stops {
			var present int
			err := s.db.QueryRowContext(ctx, `SELECT 1 FROM annotations a
				JOIN garments g ON g.id = a.garment_id
				WHERE a.id = ? AND g.id = ?`, stop.AnnotationID, stop.GarmentID).Scan(&present)
			if errors.Is(err, sql.ErrNoRows) {
				return Plan{}, ErrRouteChanged
			}
			if err != nil {
				return Plan{}, err
			}
			if i < active.Completed {
				excludeGarments[stop.GarmentID] = true
			}
		}
		limit -= active.Completed
		if minutes == 0 || minutes > active.RemainingMinutes {
			minutes = active.RemainingMinutes
		}
	} else if minutes == 0 {
		minutes = defaultMinutes
	}
	if minutes < minStopMinutes {
		return Plan{}, ErrTime
	}
	return s.plan(ctx, minutes, interests, exclusions, excludeGarments, limit)
}

func (s *Service) plan(ctx context.Context, minutes int, interests, exclusions []string, excludeGarments map[int64]bool, limit int) (Plan, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT g.id, g.name, g.ethnic, g.craft, g.province, COALESCE(g.image_url, ''), g.description, g.model_id,
			a.id, a.title, a.content
		FROM garments g JOIN annotations a ON a.garment_id = g.id
		ORDER BY g.id, a.sort_order, a.id`)
	if err != nil {
		return Plan{}, err
	}
	defer rows.Close()

	type candidate struct {
		id          int64
		name        string
		ethnic      string
		craft       string
		province    string
		imageURL    string
		description string
		modelID     sql.NullInt64
		annotation  int64
		title       string
		match       string
		score       int
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		var annotationContent string
		if err := rows.Scan(&c.id, &c.name, &c.ethnic, &c.craft, &c.province, &c.imageURL, &c.description, &c.modelID, &c.annotation, &c.title, &annotationContent); err != nil {
			return Plan{}, err
		}
		if excludeGarments[c.id] {
			continue
		}
		searchText := strings.Join([]string{c.name, c.ethnic, c.craft, c.province, c.description}, " ")
		hotspotText := c.title + " " + annotationContent
		if containsInterest(searchText+" "+hotspotText, exclusions) {
			continue
		}
		for _, interest := range interests {
			matchesHotspot := strings.Contains(hotspotText, interest)
			if matchesHotspot || strings.Contains(searchText, interest) {
				c.score += 5
				if matchesHotspot {
					c.score += 2
				}
				if c.match == "" {
					c.match = interest
				}
			}
		}
		if len(interests) > 0 && c.match == "" {
			continue
		}
		if c.modelID.Valid {
			c.score += 1
		}
		if c.score == 0 {
			c.score = 1
		}
		last := len(candidates) - 1
		if last < 0 || candidates[last].id != c.id {
			candidates = append(candidates, c)
		} else if c.score > candidates[last].score {
			candidates[last] = c
		}
	}
	if err := rows.Err(); err != nil {
		return Plan{}, err
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score == candidates[j].score {
			return candidates[i].id < candidates[j].id
		}
		return candidates[i].score > candidates[j].score
	})

	limit = min(limit, minutes/minStopMinutes)
	selected := make([]candidate, 0, limit)
	usedEthnic := make(map[string]bool)
	for _, c := range candidates {
		if len(selected) >= limit {
			break
		}
		if c.score > 0 && !usedEthnic[c.ethnic] {
			selected = append(selected, c)
			usedEthnic[c.ethnic] = true
		}
	}
	for _, c := range candidates {
		if len(selected) >= limit {
			break
		}
		already := false
		for _, s := range selected {
			if s.id == c.id {
				already = true
				break
			}
		}
		if !already {
			selected = append(selected, c)
		}
	}

	perStop := max(minutes/maxStops, minStopMinutes)
	stops := make([]Stop, 0, len(selected))
	for _, c := range selected {
		reason := "馆藏代表服饰"
		if c.match != "" {
			reason = "匹配「" + c.match + "」"
		}
		if c.modelID.Valid {
			reason += " · 可 3D 观看"
		}
		stops = append(stops, Stop{
			Order:           len(stops) + 1,
			GarmentID:       c.id,
			Name:            c.name,
			Ethnic:          c.ethnic,
			Craft:           c.craft,
			Province:        c.province,
			ImageURL:        c.imageURL,
			AnnotationID:    c.annotation,
			AnnotationTitle: c.title,
			DurationMin:     perStop,
			Reason:          reason,
		})
	}
	if len(stops) == 0 {
		return Plan{}, ErrNoMatch
	}

	title := fmt.Sprintf("%d 分钟 · 非遗服饰参观路线", minutes)
	if len(interests) > 0 {
		title = fmt.Sprintf("%d 分钟 · %s路线", minutes, strings.Join(interests, " + "))
	}
	return Plan{
		Title:        title,
		Minutes:      minutes,
		TotalMinutes: perStop * len(stops),
		Stops:        stops,
	}, nil
}

func containsInterest(text string, interests []string) bool {
	for _, interest := range interests {
		if strings.Contains(text, interest) {
			return true
		}
	}
	return false
}
