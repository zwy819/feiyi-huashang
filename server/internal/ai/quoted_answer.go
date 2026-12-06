package ai

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var supportedLine = regexp.MustCompile(`^(.+?)\s*\[\[(S[0-9]+):([^\]]+)\]\]\s*$`)

// quoteStream emits complete statements once their excerpts match this turn's evidence.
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
	statement, excerpt := strings.TrimSpace(match[1]), strings.TrimSpace(match[3])
	if count := utf8.RuneCountInString(excerpt); count < 6 || count > 180 || strings.Contains(statement, "[[") {
		return nil
	}
	for _, item := range q.evidence {
		if item.Source.ID != match[2] || !strings.Contains(item.Content, excerpt) {
			continue
		}
		item.Source.ID = fmt.Sprintf("S%d", len(q.cited)+1)
		item.Source.Snippet = excerpt
		item.Source.Verbatim = true
		q.cited = append(q.cited, item)
		statement += "[" + item.Source.ID + "]"
		q.text = append(q.text, statement)
		if err := q.emit("sources", q.sources()); err != nil {
			return err
		}
		return q.emit("delta", map[string]string{"text": statement + "\n\n"})
	}
	return nil
}
