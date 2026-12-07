package game

import "testing"

func TestHTMLUsesPrivateMediaReadinessAndProjection(t *testing.T) {
	m := mediaFixture("image", "html-content")
	m.Kind, m.Width, m.Height = "html", 0, 0
	m.Standard.MIME, m.Economy.MIME = "text/html", "text/html"
	q := qspec("withButton")
	q.Question = []TextStep{{Media: m}}
	s := startMedia(t, v2Fixture(), q)
	v := ProjectAt(s, "p1", 1000)
	if v.Gameplay.Question.Media == nil || v.Gameplay.Question.Media.Kind != "html" || v.Gameplay.Question.Answer != nil || v.Gameplay.Stage.Kind != "prepare_content" {
		t.Fatal("HTML bypassed private media presentation")
	}
	s = readyPlayers(t, s)
	if s.Gameplay.Stage.Kind != "scheduled_content" {
		t.Fatal("HTML readiness not scheduled")
	}
}
