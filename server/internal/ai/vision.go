package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type VisualAttributes struct {
	Ethnic      string   `json:"ethnic"`
	Craft       string   `json:"craft"`
	Pattern     string   `json:"pattern"`
	Dynasty     string   `json:"dynasty"`
	Keywords    []string `json:"keywords"`
	Confidence  float64  `json:"confidence"`
	Description string   `json:"description"`
	Visible     []string `json:"visible,omitempty"`
}

type VisualCandidate struct {
	GarmentID      int64    `json:"garment_id"`
	Name           string   `json:"name"`
	Dynasty        string   `json:"dynasty"`
	Ethnic         string   `json:"ethnic"`
	Craft          string   `json:"craft"`
	Province       string   `json:"province"`
	Pattern        string   `json:"pattern"`
	ImageURL       string   `json:"image_url"`
	ModelID        *int64   `json:"model_id,omitempty"`
	Score          float64  `json:"score"`
	Reason         string   `json:"reason"`
	VisibleMatches []string `json:"visible_matches,omitempty"`
}

type VisualSearchResult struct {
	Attributes VisualAttributes  `json:"attributes"`
	Candidates []VisualCandidate `json:"candidates"`
	Model      string            `json:"model"`
	LatencyMS  int64             `json:"latency_ms"`
	FollowUp   string            `json:"follow_up,omitempty"`
	Refinement *VisualRefinement `json:"refinement,omitempty"`
}

type VisualRefinement struct {
	Observed []string `json:"observed"`
	Matches  []string `json:"matches,omitempty"`
	Previous string   `json:"previous"`
	Current  string   `json:"current"`
}

const visionPrompt = `你是中国非物质文化遗产服饰的图像识别助手。visible 最多列出四条可在图中直接观察到的廓形、色彩、纹样形状或装饰位置。民族、工艺、纹样类别和年代是推测，依据不足时留空。有可辨认的传统服饰时，keywords 填 2 到 5 个用于馆藏搜索的简短中文名词，每个词单独放入数组，如「百褶裙」「菱形纹」，避免把颜色和形状拼在一个长词里。图中没有可辨认的传统服饰时，将推测和 keywords 都留空。只输出严格 JSON：
{"visible":[],"ethnic":"","craft":"","pattern":"","dynasty":"","keywords":[],"description":""}`

const minVisualMatch = 1.0

var visualAliases = strings.NewReplacer(
	"毛皮镶边", "皮毛镶边",
	"羔皮镶边", "皮毛镶边",
	"皮草镶边", "皮毛镶边",
	"百褶式裙", "百褶裙",
	"琵琶式襟", "琵琶襟",
	"斜向大襟", "斜襟",
)

func (s *Service) VisualSearch(ctx context.Context, ip, imageDataURL string, original *VisualAttributes) (*VisualSearchResult, error) {
	if s == nil || !s.Available() || s.provider == nil {
		return nil, errNotConfigured
	}
	if !strings.HasPrefix(imageDataURL, "data:image/") {
		return nil, &ChatError{Code: 40002, Message: "图片格式不正确", Retryable: false}
	}
	if !s.limiter.Allow(ip) {
		return nil, errRateLimited
	}
	if s.cfg.AIDailyTokenBudget > 0 {
		if tokens, err := s.usage.DailyTokens(ctx); err == nil && tokens >= s.cfg.AIDailyTokenBudget {
			return nil, errQuota
		}
	}

	var previous []VisualCandidate
	prompt := visionPrompt
	if original != nil {
		var err error
		previous, err = s.rankVisualCandidates(ctx, *original)
		if err != nil {
			return nil, err
		}
		guide := visualFollowUp(previous)
		if guide == "" {
			return nil, &ChatError{Code: 40002, Message: "请先识别一张有相近候选的服饰照片"}
		}
		prompt = `只分析同一件服饰的局部补拍。` + guide +
			`只记录局部照片中能直接看到的细节。最多四条 visible，每条为短语；keywords 只填出现在 visible 中的局部结构或纹样短词。不要从局部推断民族、工艺或年代。看不清就留空。只输出 JSON：{"visible":[],"keywords":[]}`
	}

	start := time.Now()
	raw, usage, err := s.provider.VisionJSON(ctx, s.cfg.AIVisionModel, imageDataURL, prompt)
	var attrs VisualAttributes
	if err == nil {
		attrs, err = parseVisualAttributes(raw)
		if err != nil {
			err = fmt.Errorf("parse vision result: %w", err)
		}
	}
	status := "ok"
	if err != nil {
		status = statusForError(err)
	}
	_ = s.usage.Record(ctx, UsageRecord{
		SessionHash: hashKey(ip), Endpoint: "vision-search", Model: s.cfg.AIVisionModel,
		PromptTokens: usage.PromptTokens, CompletionTokens: usage.CompletionTokens,
		LatencyMS: time.Since(start).Milliseconds(), Status: status,
	})
	if err != nil {
		return nil, err
	}

	if original != nil {
		candidates, refinement, err := s.refineVisualCandidates(ctx, *original, attrs, previous)
		if err != nil {
			return nil, err
		}
		return &VisualSearchResult{
			Attributes: *original, Candidates: candidates, Refinement: &refinement,
			Model: s.cfg.AIVisionModel, LatencyMS: time.Since(start).Milliseconds(),
		}, nil
	}

	candidates, err := s.rankVisualCandidates(ctx, attrs)
	if err != nil {
		return nil, err
	}
	return &VisualSearchResult{
		Attributes: attrs,
		Candidates: candidates,
		Model:      s.cfg.AIVisionModel,
		LatencyMS:  time.Since(start).Milliseconds(),
		FollowUp:   visualFollowUp(candidates),
	}, nil
}

func visualFollowUp(candidates []VisualCandidate) string {
	if len(candidates) < 2 || candidates[1].Score < candidates[0].Score*0.7 {
		return ""
	}
	first, second := candidates[0], candidates[1]
	if first.Pattern != "" && second.Pattern != "" && first.Pattern != second.Pattern {
		return fmt.Sprintf("请补拍纹样最完整的位置，让轮廓清晰入镜，便于区分候选档案中的「%s」和「%s」。", first.Pattern, second.Pattern)
	}
	if first.Craft != "" && second.Craft != "" && first.Craft != second.Craft {
		return fmt.Sprintf("请近拍服饰边缘或装饰接缝，保留布片边缘、针脚和染色交界，便于区分「%s」和「%s」。", first.Craft, second.Craft)
	}
	return "请补拍最能看清形制的位置，例如衣襟、腰头或裙摆接缝，把部位边界拍完整。"
}

func (s *Service) refineVisualCandidates(ctx context.Context, original, closeUp VisualAttributes, candidates []VisualCandidate) ([]VisualCandidate, VisualRefinement, error) {
	refinement := VisualRefinement{
		Observed: append([]string{}, closeUp.Visible...), Previous: candidates[0].Name,
	}
	originalText := strings.Join(append(append([]string{}, original.Visible...), original.Keywords...), " ")
	newTerms := make([]string, 0, len(closeUp.Keywords))
	for _, term := range closeUp.Keywords {
		term = strings.TrimSpace(term)
		if len([]rune(term)) >= 2 && !strings.Contains(visualAliases.Replace(originalText), visualAliases.Replace(term)) {
			newTerms = append(newTerms, term)
		}
	}
	closeUp = VisualAttributes{Visible: closeUp.Visible, Keywords: newTerms}
	matchesByID := make(map[int64][]string)
	for i := range candidates {
		item := &candidates[i]
		garment, err := s.toolbox.GetGarment(ctx, item.GarmentID)
		if err != nil {
			return nil, refinement, err
		}
		// Each added point must come from a new, visible term matched by the scorer.
		_, _, matches := visualScore(closeUp, *item, garment.Material, garment.Pattern, garment.Description)
		for _, match := range matches {
			if !strings.Contains(visualAliases.Replace(originalText), visualAliases.Replace(match)) {
				matchesByID[item.GarmentID] = append(matchesByID[item.GarmentID], match)
				item.Score += 2.5
			}
		}
		item.VisibleMatches = append(item.VisibleMatches, matchesByID[item.GarmentID]...)
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
	refinement.Current = candidates[0].Name
	refinement.Matches = matchesByID[candidates[0].GarmentID]
	return candidates, refinement, nil
}

func parseVisualAttributes(raw string) (VisualAttributes, error) {
	text := strings.TrimSpace(raw)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		return VisualAttributes{}, fmt.Errorf("no json object: %q", text)
	}
	var attrs VisualAttributes
	if err := json.Unmarshal([]byte(text[start:end+1]), &attrs); err != nil {
		return VisualAttributes{}, err
	}
	if attrs.Confidence < 0 {
		attrs.Confidence = 0
	}
	if attrs.Confidence > 1 {
		attrs.Confidence = 1
	}
	return attrs, nil
}

func (s *Service) rankVisualCandidates(ctx context.Context, attrs VisualAttributes) ([]VisualCandidate, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, dynasty, ethnic, craft, material, pattern, province, description, image_url, model_id FROM garments`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]VisualCandidate, 0)
	if attrs.Ethnic == "" && attrs.Craft == "" && attrs.Pattern == "" && len(attrs.Keywords) == 0 && len(attrs.Visible) == 0 {
		return out, nil
	}
	for rows.Next() {
		var item VisualCandidate
		var material, description string
		var modelID sql.NullInt64
		if err := rows.Scan(&item.GarmentID, &item.Name, &item.Dynasty, &item.Ethnic, &item.Craft,
			&material, &item.Pattern, &item.Province, &description, &item.ImageURL, &modelID); err != nil {
			return nil, err
		}
		if modelID.Valid {
			item.ModelID = &modelID.Int64
		}
		score, reasons, visible := visualScore(attrs, item, material, item.Pattern, description)
		if score < minVisualMatch {
			continue
		}
		item.Score = score
		item.Reason = strings.Join(reasons, "；")
		item.VisibleMatches = visible
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].GarmentID < out[j].GarmentID
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > 5 {
		out = out[:5]
	}
	return out, nil
}

func visualScore(attrs VisualAttributes, item VisualCandidate, material, pattern, description string) (float64, []string, []string) {
	score := 0.0
	var reasons []string
	var visibleMatches []string
	if attrs.Ethnic != "" && textMatch(item.Ethnic, attrs.Ethnic) {
		score += 3
		reasons = append(reasons, "民族推测与档案一致："+item.Ethnic)
	}
	if attrs.Craft != "" && textMatch(item.Craft, attrs.Craft) {
		score += 3
		reasons = append(reasons, "工艺推测与档案一致："+item.Craft)
	}
	patternText := visualAliases.Replace(pattern)
	description = visualAliases.Replace(description)
	if attrs.Pattern != "" && textMatch(patternText, visualAliases.Replace(attrs.Pattern)) {
		score += 2
		reasons = append(reasons, "档案纹样："+pattern)
	} else if attrs.Pattern != "" && textMatch(description, visualAliases.Replace(attrs.Pattern)) {
		score += 1
		reasons = append(reasons, "馆藏说明提到的纹样："+attrs.Pattern)
	}
	if attrs.Dynasty != "" && textMatch(item.Dynasty, attrs.Dynasty) {
		score += 0.5
	}
	name := visualAliases.Replace(item.Name)
	observed := visualAliases.Replace(strings.Join(attrs.Visible, " "))
	structure := visualAliases.Replace(material) + " " + patternText
	seen := make(map[string]bool)
	for _, term := range []string{"树皮衣", "百褶裙", "马面裙", "筒裙", "旗袍", "肚兜", "短袄", "头帕", "围裙", "披肩", "围腰", "皮毛镶边", "盘扣", "琵琶襟", "斜襟", "对襟"} {
		if !strings.Contains(observed, term) || !strings.Contains(name+" "+structure+" "+description, term) {
			continue
		}
		if strings.Contains(name, term) {
			score += 2.5
		} else {
			score += 1.5
		}
		visibleMatches = append(visibleMatches, term)
		seen[term] = true
	}
	fallback := 0.0
	for _, keyword := range attrs.Keywords {
		keyword = visualAliases.Replace(strings.TrimSpace(keyword))
		if len([]rune(keyword)) < 2 || seen[keyword] {
			continue
		}
		switch keyword {
		case "服装", "服饰", "传统服饰", "衣服", "布料", "织物", "黑色", "白色", "红色", "蓝色", "绿色", "黄色":
			continue
		}
		seen[keyword] = true
		switch {
		case strings.Contains(name, keyword) && len([]rune(keyword)) >= 3:
			score += 2.5
		case strings.Contains(structure, keyword):
			score += 1
		case strings.Contains(item.Craft+" "+description, keyword) && fallback < 1:
			fallback += 0.5
		default:
			continue
		}
		if strings.Contains(observed, keyword) {
			visibleMatches = append(visibleMatches, keyword)
		} else if len(reasons) < 3 {
			reasons = append(reasons, "检索词「"+keyword+"」")
		}
	}
	return score + fallback, reasons, visibleMatches
}

func textMatch(haystack, needle string) bool {
	haystack = strings.ToLower(strings.TrimSpace(haystack))
	needle = strings.ToLower(strings.TrimSpace(needle))
	if haystack == "" || needle == "" {
		return false
	}
	if strings.Contains(haystack, needle) || strings.Contains(needle, haystack) {
		return true
	}
	for _, part := range strings.FieldsFunc(needle, func(r rune) bool {
		return r == '+' || r == '、' || r == '/' || r == '，' || r == ' '
	}) {
		part = strings.TrimSpace(part)
		if len([]rune(part)) >= 2 && strings.Contains(haystack, part) {
			return true
		}
	}
	return false
}
