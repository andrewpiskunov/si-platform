package siq

import (
	"bytes"
	"context"
	"testing"

	"siplatform/internal/packs"
)

func TestLocalHTMLContentRoundTrip(t *testing.T) {
	xml := `<package name="HTML" version="5.0"><rounds><round name="Round"><themes><theme name="Theme"><questions><question price="100"><params><param name="question" type="content"><item type="html" isRef="true">question.html</item></param></params><right><answer>Ответ</answer></right></question></questions></theme></themes></round></rounds></package>`
	a := readArchive(t, archiveBytes(t, entry{"content.xml", []byte(xml), 0}, entry{"Html/question.html", []byte("<h1>Question</h1>"), 0}))
	if !packs.Playable(a.Issues) {
		t.Fatalf("local HTML rejected: %+v", a.Issues)
	}
	var out bytes.Buffer
	if err := Write(context.Background(), &out, a.Document, a.Assets); err != nil {
		t.Fatal(err)
	}
	b := readArchive(t, out.Bytes())
	if !packs.Playable(b.Issues) || b.Document.Rounds[0].Themes[0].Questions[0].Content("question")[0].Type != "html" {
		t.Fatal("HTML lost in roundtrip", b.Issues)
	}
}
