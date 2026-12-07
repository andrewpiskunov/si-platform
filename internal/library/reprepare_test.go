package library

import (
	"context"
	"errors"
	"strings"
	"testing"

	"siplatform/internal/accounts"
	"siplatform/internal/media"
	"siplatform/internal/packs"
)

func TestReprepareImportPreservesPackIdentityAndImmutableHistory(t *testing.T) {
	s, p := setup(t)
	owner := identity(t, p, "owner", "author", "session")
	other := identity(t, p, "other", "author", "session")
	op, ok := any(s).(interface {
		ReprepareFromImport(context.Context, accounts.Identity, string, int, string) (Draft, error)
	})
	if !ok {
		t.Fatal("repreparing a saved archive cannot update its existing pack")
	}
	asset := preparedImage()
	rawAsset := asset
	rawAsset.Prepared = nil
	doc := document("Preserved package")
	doc.Rounds[0].Themes[0].Questions[0].Params[0].Items = []packs.Content{{Type: "image", Value: "photo.png", IsRef: true}}
	original := strings.Repeat("f", 64)
	old, err := s.Create(ctx, owner, Save{Document: doc, Assets: []Asset{rawAsset}, OriginalKey: original})
	if err != nil {
		t.Fatal(err)
	}
	ready, err := s.Create(ctx, owner, Save{Document: doc, Assets: []Asset{asset}, OriginalKey: original, ImportID: strings.Repeat("a", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := op.ReprepareFromImport(ctx, other, old.Card.ID, 1, ready.Card.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("foreign target allowed", err)
	}
	updated, err := op.ReprepareFromImport(ctx, owner, old.Card.ID, 1, ready.Card.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Card.ID != old.Card.ID || updated.Card.Revision != 2 || updated.Assets[0].Prepared == nil || !packs.Playable(updated.PlayIssues) {
		t.Fatal("reprepared identity/readiness lost", updated.Card, updated.PlayIssues)
	}
	prior, err := s.Get(ctx, owner, old.Card.ID, 1)
	if err != nil || prior.Assets[0].Prepared != nil || prior.OriginalKey != original {
		t.Fatal("old revision mutated", err)
	}
	if _, err := op.ReprepareFromImport(ctx, owner, old.Card.ID, 1, ready.Card.ID); !errors.Is(err, ErrConflict) {
		t.Fatal("stale revision accepted", err)
	}
	wrong := doc
	wrong.Name = "Different package"
	different, err := s.Create(ctx, owner, Save{Document: wrong, Assets: []Asset{asset}, OriginalKey: original, ImportID: strings.Repeat("b", 32)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := op.ReprepareFromImport(ctx, owner, old.Card.ID, 2, different.Card.ID); !errors.Is(err, ErrInvalid) {
		t.Fatal("different document replaced existing package", err)
	}
}

func TestReprepareAudioOnlyMP4KeepsOriginalSourceIdentity(t *testing.T) {
	s, p := setup(t)
	owner := identity(t, p, "owner", "author", "session")
	asset := preparedImage()
	asset.Name = "Audio/song.m4a"
	asset.ContentType = "audio/mp4"
	asset.Prepared = &media.Prepared{Kind: "audio", DurationMS: 1000, Standard: media.Variant{Key: strings.Repeat("2", 64), MIME: "audio/mp4", Size: 40}, Economy: media.Variant{Key: strings.Repeat("3", 64), MIME: "audio/mp4", Size: 20}}
	raw := asset
	raw.Prepared = nil
	raw.ContentType = "video/mp4"
	doc := document("Audio-only MP4")
	doc.Rounds[0].Themes[0].Questions[0].Params[0].Items = []packs.Content{{Type: "audio", Value: "song.m4a", IsRef: true}}
	old, err := s.Create(ctx, owner, Save{Document: doc, Assets: []Asset{raw}, OriginalKey: strings.Repeat("f", 64)})
	if err != nil {
		t.Fatal(err)
	}
	ready, err := s.Create(ctx, owner, Save{Document: doc, Assets: []Asset{asset}, OriginalKey: strings.Repeat("f", 64), ImportID: strings.Repeat("a", 32)})
	if err != nil {
		t.Fatal(err)
	}
	updated, err := s.ReprepareFromImport(ctx, owner, old.Card.ID, 1, ready.Card.ID)
	if err != nil || updated.Card.Revision != 2 || updated.Assets[0].ContentType != "audio/mp4" {
		t.Fatal("validated MP4 MIME normalization rejected", err)
	}
}
