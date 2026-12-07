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
	if strings.TrimSpace(line) == "[[PARTIAL]]" {
		q.partial = true
		return nil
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
