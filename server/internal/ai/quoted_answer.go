package ai

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var supportedLine = regexp.MustCompile(`^\[\[(S[0-9]+):([^\]]+)\]\]$`)

// quoteStream only publishes excerpts found verbatim in this turn's evidence.
type quoteStream struct {
	evidence []evidenceItem
	cited    []evidenceItem
	text     []string
	pending  string
	emit     EmitFunc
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
	match := supportedLine.FindStringSubmatch(strings.TrimSpace(line))
	if match == nil || len(q.cited) >= 6 {
		return nil
	}
	excerpt := strings.TrimSpace(match[2])
	if count := utf8.RuneCountInString(excerpt); count < 6 || count > 180 {
		return nil
	}
	for _, item := range q.cited {
		if strings.TrimRight(item.Source.Snippet, "。！？") == strings.TrimRight(excerpt, "。！？") {
			return nil
		}
	}
	for _, item := range q.evidence {
		if item.Source.ID != match[1] || !strings.Contains(item.Content, excerpt) {
			continue
		}
		item.Source.ID = fmt.Sprintf("S%d", len(q.cited)+1)
		item.Source.Snippet = excerpt
		item.Source.Verbatim = true
		q.cited = append(q.cited, item)
		statement := excerpt + "[" + item.Source.ID + "]"
		q.text = append(q.text, statement)
		if err := q.emit("sources", q.sources()); err != nil {
			return err
		}
		return q.emit("delta", map[string]string{"text": statement + "\n\n"})
	}
	return nil
}
