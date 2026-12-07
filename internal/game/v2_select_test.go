package game

import (
	"encoding/json"
	"strings"
	"testing"
)

func selectSpec(t *testing.T) QuestionSpec {
	t.Helper()
	b, _ := json.Marshal(qspec("withButton"))
	var fields map[string]any
	_ = json.Unmarshal(b, &fields)
	fields["answer_type"] = "select"
	fields["answer_options"] = []map[string]string{{"id": "A", "text": "Художник"}, {"id": "B", "text": "Нейросеть"}}
	fields["right"] = []string{"A"}
	b, _ = json.Marshal(fields)
	var spec QuestionSpec
	if err := json.Unmarshal(b, &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

func TestSelectProjectionAndServerAnswerValidation(t *testing.T) {
	s := do(t, v2Fixture(), "host", "begin_question", BeginQuestionPayload{Question: selectSpec(t)})
	b, _ := json.Marshal(ProjectAt(s, "p1", 1000))
	if !strings.Contains(string(b), `"answer_options":[{"id":"A","text":"Художник"},{"id":"B","text":"Нейросеть"}]`) || strings.Contains(string(b), `"answer":`) || strings.Contains(string(b), `"right"`) {
		t.Fatalf("choices missing or correct answer leaked: %s", b)
	}
	s = do(t, s, "host", "open_buzzer", dep(s))
	s = do(t, s, "p1", "buzz", dep(s))
	rejected(t, s, "p1", "answer", with(s, "text", "unknown"), 1000)
	s = do(t, s, "p1", "answer", with(s, "text", "A"))
	if *s.Gameplay.Question.Players[0].Answer != "A" {
		t.Fatal("selected ID not persisted")
	}
	s = judge(t, s, "p1", true)
	if s.Participants[1].Score != 100 {
		t.Fatal("choice question did not use ordinary scoring")
	}
}

func TestDirectSelectSpecRejectsUnknownCorrectOption(t *testing.T) {
	q := selectSpec(t)
	q.Right = []string{"Z"}
	rejected(t, v2Fixture(), "host", "begin_question", BeginQuestionPayload{Question: q}, 1000)
}
