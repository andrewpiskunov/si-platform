package media

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

const HTMLMaxBytes = 2 << 20
const HTMLPolicy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; base-uri 'none'; form-action 'none'"

// PrepareHTML never executes the document. Both direct HTTP delivery and the
// browser's opaque-origin iframe independently enforce its sandbox.
func PrepareHTML(ctx context.Context, source io.Reader, size int64, directory string) (*Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, mediaError(Code(err))
	}
	if source == nil || size <= 0 {
		return nil, mediaError("invalid")
	}
	if size > HTMLMaxBytes {
		return nil, mediaError("too_large")
	}
	b, err := io.ReadAll(io.LimitReader(contextReader{ctx, source}, size+1))
	if err != nil || int64(len(b)) != size || !utf8.Valid(b) {
		return nil, mediaError("invalid")
	}
	body := append([]byte(`<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="`+HTMLPolicy+`">`), b...)
	dir, err := os.MkdirTemp(directory, "html-")
	if err != nil {
		return nil, mediaError("unavailable")
	}
	r := &Result{directory: dir}
	path := filepath.Join(dir, "document.html")
	if err := os.WriteFile(path, body, 0600); err != nil {
		r.Close()
		return nil, mediaError("unavailable")
	}
	v := Variant{Key: fmt.Sprintf("%x", sha256.Sum256(body)), MIME: "text/html", Size: int64(len(body))}
	r.Prepared = Prepared{Kind: "html", Standard: v, Economy: v}
	r.Files = []Output{{Key: v.Key, Path: path, MIME: v.MIME, Size: v.Size}}
	return r, nil
}
