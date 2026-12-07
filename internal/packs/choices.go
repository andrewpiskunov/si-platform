package packs

import (
	"encoding/json"
	"fmt"
	"strings"
)

// AnswerOption contains public labels only; correctness stays in Question.Right.
type AnswerOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func ValidAnswerOptions(kind string, options []AnswerOption, right []string) bool {
	if kind == "" || kind == "text" {
		return len(options) == 0
	}
	if kind != "select" || len(options) < 2 || len(options) > 12 || len(right) == 0 {
		return false
	}
	seen := map[string]bool{}
	total := 0
	for _, option := range options {
		if len(option.ID) == 0 || len(option.ID) > 64 || seen[option.ID] || strings.TrimSpace(option.Text) == "" || len(option.Text) > 512 {
			return false
		}
		for _, c := range option.ID {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				return false
			}
		}
		seen[option.ID] = true
		b, _ := json.Marshal(option)
		total += len(b)
	}
	if total > 4096 {
		return false
	}
	for _, id := range right {
		if !seen[id] {
			return false
		}
	}
	return true
}

// Choices decodes SIQ's named content parameters without dropping unsupported
// media, timing, or nested fields from an option.
func Choices(q Question) ([]AnswerOption, error) {
	kind := ""
	var group *Parameter
	for i := range q.Params {
		p := &q.Params[i]
		if p.Name == "answerType" {
			kind = p.Value
		}
		if p.Name == "answerOptions" {
			group = p
		}
	}
	bad := fmt.Errorf("Нужны 2–12 текстовых вариантов с уникальными ID; правильный ответ должен указывать ID варианта")
	if group == nil {
		if ValidAnswerOptions(kind, nil, q.Right) {
			return nil, nil
		}
		return nil, bad
	}
	if kind != "select" || group.Type != "group" || group.Value != "" || len(group.Items) > 0 || group.NumberSet != nil {
		return nil, bad
	}
	options := make([]AnswerOption, 0, len(group.Params))
	for _, p := range group.Params {
		if p.Type != "content" || p.Value != "" || p.NumberSet != nil || len(p.Params) > 0 || len(p.Items) == 0 {
			return nil, bad
		}
		lines := make([]string, 0, len(p.Items))
		for _, c := range p.Items {
			if c.Type != "text" || c.IsRef || c.DurationMS != 0 || c.WaitForFinish || c.Placement != "" && c.Placement != "screen" {
				return nil, bad
			}
			lines = append(lines, c.Value)
		}
		options = append(options, AnswerOption{ID: p.Name, Text: strings.Join(lines, "\n")})
	}
	if !ValidAnswerOptions(kind, options, q.Right) {
		return nil, bad
	}
	return options, nil
}
