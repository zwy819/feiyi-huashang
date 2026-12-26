package tour

import (
	"context"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const number = `-?[0-9零〇一二两三四五六七八九十百]+`

var (
	durationRE  = regexp.MustCompile(`(` + number + `(?:[.．][0-9]+)?|半)\s*(个半小时|个?小时|分钟|刻钟|(?i:min(?:ute)?s?)\b)`)
	remainingRE = regexp.MustCompile(`(?:只剩|还剩|剩下|剩余|改为|改成)(?:时间)?(?:还有|为|是|了)?\s*` + durationRE.String())
	countRE     = regexp.MustCompile(`(?:只看|最多|不超过|看|安排)\s*(` + number + `)\s*(?:件|站)`)
	intentRE    = regexp.MustCompile(`不想看|不要看?|不看|排除|跳过|避开|不含|除了|只看|想看|优先|喜欢|再看|看看|[，,。；;]`)
	digits      = strings.NewReplacer("零", "0", "〇", "0", "一", "1", "二", "2", "两", "2", "三", "3", "四", "4", "五", "5", "六", "6", "七", "7", "八", "8", "九", "9")
)

func parseNumber(text string) int {
	text = digits.Replace(text)
	total := 0
	if strings.HasPrefix(text, "1百") {
		total = 100
		text = strings.TrimPrefix(text, "1百")
	}
	if tens, ones, found := strings.Cut(text, "十"); found {
		if tens == "" {
			tens = "1"
		}
		digit, err := strconv.Atoi(tens)
		if err != nil || len(tens) != 1 || len(ones) > 1 {
			return -1
		}
		total += digit * 10
		text = ones
	}
	if text == "" {
		return total
	}
	value, err := strconv.Atoi(text)
	if err != nil || value > maxMinutes {
		return -1
	}
	return total + value
}

// QueryMinutes 解析本轮明确给出的时长。零表示没有指定，沿用规划器的默认预算。
func QueryMinutes(query string) (int, error) {
	// “已经看了六分钟，现在只剩十分钟”只按后面的可用时间规划。
	if remaining := remainingRE.FindStringIndex(query); remaining != nil {
		query = query[remaining[0]:]
	}
	minutes := 0
	previousHour := false
	for _, match := range durationRE.FindAllStringSubmatch(query, -1) {
		// 语音转写可将“十分钟”规整为“10min”，也可与中文小时连用。
		isMinute := match[2] == "分钟" || strings.HasPrefix(strings.ToLower(match[2]), "min")
		if minutes > 0 && (!previousHour || !isMinute) {
			return 0, ErrInvalidBudget
		}
		previousHour = match[2] == "小时" || match[2] == "个小时"
		value := parseNumber(match[1])
		if match[1] == "半" && strings.HasSuffix(match[2], "小时") {
			value = 30
		} else {
			if value <= 0 || value > maxMinutes {
				return 0, ErrInvalidBudget
			}
			switch match[2] {
			case "小时", "个小时":
				value *= 60
			case "个半小时":
				value = value*60 + 30
			case "刻钟":
				value *= 15
			}
		}
		minutes += value
		if minutes > maxMinutes {
			return 0, ErrInvalidBudget
		}
	}
	return minutes, nil
}

func (s *Service) PlanQuery(ctx context.Context, query string, active *ActiveRoute) (Plan, error) {
	minutes, err := QueryMinutes(query)
	if err != nil {
		return Plan{}, err
	}
	limit := maxStops
	if match := countRE.FindStringSubmatch(query); match != nil {
		limit = min(limit, parseNumber(match[1]))
		if limit < 1 {
			return Plan{}, ErrNoMatch
		}
	}
	terms := []string{"刺绣", "银饰", "蜡染", "织锦", "挑花", "缂丝", "扎染", "印花"}
	rows, err := s.db.QueryContext(ctx, `SELECT name, ethnic, province, craft FROM garments`)
	if err != nil {
		return Plan{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var name, ethnic, province, craft string
		if err := rows.Scan(&name, &ethnic, &province, &craft); err != nil {
			return Plan{}, err
		}
		terms = append(terms, name, ethnic, province)
		terms = append(terms, strings.Split(craft, "+")...)
	}
	if err := rows.Err(); err != nil {
		return Plan{}, err
	}
	slices.SortStableFunc(terms, func(left, right string) int { return len(right) - len(left) })
	var interests, exclusions []string
	negative := false
	start := 0
	query += "。"
	for _, position := range intentRE.FindAllStringIndex(query, -1) {
		phrase := query[start:position[0]]
		target := &interests
		if negative {
			target = &exclusions
		}
		for _, term := range terms {
			if term != "" && strings.Contains(phrase, term) {
				if !slices.Contains(*target, term) {
					*target = append(*target, term)
				}
				phrase = strings.ReplaceAll(phrase, term, " ")
			}
		}
		switch query[position[0]:position[1]] {
		case "不想看", "不要", "不要看", "不看", "排除", "跳过", "避开", "不含", "除了":
			negative = true
		default:
			negative = false
		}
		start = position[1]
	}
	return s.planVisit(ctx, minutes, interests, exclusions, active, limit)
}
