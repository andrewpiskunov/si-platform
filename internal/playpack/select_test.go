package playpack

import (
	"encoding/json"
	"testing"

	"siplatform/examples"
	"siplatform/internal/packs"
)

func TestSelectQuestionPreservesOptionIDsAndLabels(t *testing.T) {
	d := examples.Demo()
	q := &d.Rounds[0].Themes[0].Questions[0]
	q.Right = []string{"A"}
	q.Params = append(q.Params,
		packs.Parameter{Name: "answerType", Value: "select"},
		packs.Parameter{Name: "answerOptions", Type: "group", Params: []packs.Parameter{
			{Name: "A", Type: "content", Items: []packs.Content{{Type: "text", Value: "Художник"}}},
			{Name: "B", Type: "content", Items: []packs.Content{{Type: "text", Value: "Нейросеть"}}},
		}})
	if issues := packs.Validate(d); !packs.Playable(issues) {
		t.Fatalf("valid SIQ choice rejected: %+v", issues)
	}
	spec, err := Compile(d, q.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(spec)
	var got struct {
		AnswerType string `json:"answer_type"`
		Options    []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"answer_options"`
	}
	_ = json.Unmarshal(raw, &got)
	if got.AnswerType != "select" || len(got.Options) != 2 || got.Options[0].ID != "A" || got.Options[0].Text != "Художник" || got.Options[1].ID != "B" {
		t.Fatalf("option identity or label lost: %s", raw)
	}
	for _, mutation := range []string{"duplicate", "unknown_right", "missing", "media_option"} {
		t.Run(mutation, func(t *testing.T) {
			var copyDoc packs.Document
			raw, _ := json.Marshal(d)
			_ = json.Unmarshal(raw, &copyDoc)
			q := &copyDoc.Rounds[0].Themes[0].Questions[0]
			opts := &q.Params[len(q.Params)-1]
			switch mutation {
			case "duplicate":
				opts.Params[1].Name = "A"
			case "unknown_right":
				q.Right = []string{"Z"}
			case "missing":
				opts.Params = nil
			case "media_option":
				opts.Params[0].Items[0].Type = "image"
			}
			if packs.Playable(packs.Validate(copyDoc)) {
				t.Fatal("invalid options accepted by document validator")
			}
			if _, err := Compile(copyDoc, q.ID); err == nil {
				t.Fatal("invalid options accepted by compiler")
			}
		})
	}
}
