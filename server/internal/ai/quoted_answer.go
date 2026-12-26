package ai

import (
	"fmt"
	"regexp"
	"strings"
)

var passageReference = regexp.MustCompile(`\[\[S[0-9]+\.[0-9]+\]\]`)

// quoteStream only publishes excerpts found verbatim in this turn's evidence.
type quoteStream struct {
	passages map[string]evidenceItem
	cited    []evidenceItem
	text     []string
	pending  string
	emit     EmitFunc
	partial  bool
}

func (q *quoteStream) sources() []Source {
	sources := make([]Source, 0, len(q.cited))
	for _, item := range q.cited {
		sources = append(sources, item.Source)
	}
	return sources
}

func (q *quoteStream) coverageNotice(question string, pair *ComparisonContext) string {
	if pair != nil && containsAny(question, []string{"两件", "两侧", "分别", "相比", "区别", "不同", "差别", "一样"}) {
		var covered [2]bool
		for _, item := range q.cited {
			for side, id := range pair.GarmentIDs {
				if item.Source.GarmentID == id {
					covered[side] = true
				}
			}
		}
		if covered[0] != covered[1] {
			if covered[0] {
				return "本次引文只覆盖左侧展品，缺少右侧展品的直接依据。"
			}
			return "本次引文只覆盖右侧展品，缺少左侧展品的直接依据。"
		}
	}
	if q.partial {
		return "现有出处只覆盖了问题中的部分内容。"
	}
	return ""
}

func (q *quoteStream) write(delta string) error {
	q.pending += delta
	for {
		line, rest, ok := strings.Cut(q.pending, "\n")
		if !ok {
			return nil
		}
		q.pending = rest
		if err := q.addLine(line); err != nil {
			return err
		}
	}
}

func (q *quoteStream) addLine(line string) error {
	line = strings.TrimSpace(line)
	if line == "[[PARTIAL]]" {
		q.partial = true
		return nil
	}
	// 部分模型把单独一行的原句编号简写成 [S1.2]。仍须命中本轮的完整编号。
	if strings.HasPrefix(line, "[S") && strings.HasSuffix(line, "]") {
		if _, ok := q.passages["["+line+"]"]; ok {
			line = "[" + line + "]"
		}
	}
	for _, ref := range passageReference.FindAllString(line, -1) {
		item, ok := q.passages[ref]
		if !ok || len(q.cited) >= 6 {
			continue
		}
		if q.alreadyCited(item) {
			continue
		}
		item.Source.ID = fmt.Sprintf("S%d", len(q.cited)+1)
		item.Source.Verbatim = true
		q.cited = append(q.cited, item)
		statement := item.Source.Snippet + "[" + item.Source.ID + "]"
		q.text = append(q.text, statement)
		if err := q.emit("sources", q.sources()); err != nil {
			return err
		}
		if err := q.emit("delta", map[string]string{"text": statement + "\n\n"}); err != nil {
			return err
		}
	}
	return nil
}

func (q *quoteStream) alreadyCited(item evidenceItem) bool {
	for _, previous := range q.cited {
		if previous.Source.URL == item.Source.URL && previous.Source.Title == item.Source.Title &&
			strings.TrimRight(previous.Source.Snippet, "。！？") == strings.TrimRight(item.Source.Snippet, "。！？") {
			return true
		}
	}
	return false
}
