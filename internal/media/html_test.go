package media

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestPrepareHTMLPreservesMarkupInBoundedIsolatedDocument(t *testing.T) {
	p := &Processor{options: Options{Directory: t.TempDir()}}
	source := `<!doctype html><h1>Вопрос</h1><script>parent.compromised=true</script>`
	r, err := p.Prepare(context.Background(), "html", strings.NewReader(source), int64(len(source)))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if r.Prepared.Kind != "html" || r.Prepared.Standard.MIME != "text/html" || len(r.Files) != 1 {
		t.Fatalf("invalid HTML manifest: %+v", r)
	}
	b, err := os.ReadFile(r.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "default-src 'none'") || !strings.Contains(string(b), source) || r.Prepared.Standard.Key != fmt.Sprintf("%x", sha256.Sum256(b)) {
		t.Fatal("HTML body, isolation policy, or content identity lost")
	}
	for _, tc := range []struct {
		body string
		size int64
	}{
		{"x", 2<<20 + 1}, {"\xff", 1}, {"x", 2}, {"xx", 1}, {"", 0},
	} {
		if r, err := p.Prepare(context.Background(), "html", strings.NewReader(tc.body), tc.size); err == nil {
			r.Close()
			t.Fatal("invalid HTML accepted", tc)
		}
	}
}
