package library

import (
	"context"
	"reflect"

	"siplatform/internal/accounts"
	"siplatform/internal/packs"
)

// ReprepareFromImport adopts derivatives from a fresh trusted import of the
// exact same archive. It adds an immutable revision and never replaces edits.
// This is an operator/ingest API, not an HTTP request payload.
func (s *Service) ReprepareFromImport(ctx context.Context, actor accounts.Identity, packID string, base int, sourceID string) (Draft, error) {
	a, err := s.begin(ctx, actor, "drafts:write", false, packID)
	if err != nil {
		return Draft{}, err
	}
	defer a.close()
	if err := a.owner(); err != nil {
		return Draft{}, err
	}
	if base != a.pack.current {
		return Draft{}, ErrConflict
	}
	var sourceRevision int
	err = a.tx.QueryRow(ctx, `SELECT current_revision FROM library_packs WHERE id=$1 AND owner_id=$2 AND deleted_at IS NULL AND import_id IS NOT NULL AND NOT blocked`, sourceID, a.actor.User.ID).Scan(&sourceRevision)
	if err != nil {
		return Draft{}, ErrNotFound
	}
	prior, err := load(ctx, a.tx, packID, base)
	if err != nil {
		return Draft{}, err
	}
	source, err := load(ctx, a.tx, sourceID, sourceRevision)
	if err != nil {
		return Draft{}, err
	}
	if prior.OriginalKey == "" || prior.OriginalKey != source.OriginalKey || !reflect.DeepEqual(prior.Document, source.Document) || len(prior.Assets) != len(source.Assets) {
		return Draft{}, ErrInvalid
	}
	for i, asset := range prior.Assets {
		next := source.Assets[i]
		// MP4 sniffing identifies its container before isolated stream probing
		// can establish that this is audio-only. Its bytes/key/name stay fixed.
		if asset.ContentType == "video/mp4" && next.ContentType == "audio/mp4" && next.Prepared != nil && next.Prepared.Kind == "audio" {
			asset.ContentType = next.ContentType
		}
		asset.Prepared, next.Prepared = nil, nil
		if !reflect.DeepEqual(asset, next) {
			return Draft{}, ErrInvalid
		}
	}
	if !packs.Playable(source.Issues) || !packs.Playable(source.PlayIssues) {
		return Draft{}, ErrInvalid
	}
	result, err := updateInAccess(ctx, a, packID, base, Save{Document: prior.Document, Assets: source.Assets, OriginalKey: prior.OriginalKey, Issues: source.AssetIssues}, false)
	if err != nil {
		return Draft{}, err
	}
	if err := a.tx.Commit(ctx); err != nil {
		return Draft{}, err
	}
	return result, nil
}
