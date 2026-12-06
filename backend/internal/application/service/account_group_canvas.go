package service

import (
	"context"
	"encoding/json"
	"errors"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

type CanvasQuery struct {
	Scene, Kind, Platform, Q, FocusKind, Scope, Version string
	ID, FocusID                                         int64
	Offset, Limit                                       int
	// BatchOffset and BatchSize describe the graph batch candidates are shown against; only used when HasBatch.
	BatchOffset, BatchSize int
	HasBatch               bool
	Simple                 bool
}
type CanvasOperation struct {
	Type       string  `json:"type"`
	AccountID  int64   `json:"account_id"`
	GroupID    int64   `json:"group_id"`
	AccountIDs []int64 `json:"account_ids"`
}
type CanvasChanges struct {
	Versions   map[int64]string  `json:"group_versions"`
	Operations []CanvasOperation `json:"operations"`
}

var ErrCanvasInvalid = infraerrors.BadRequest("INVALID_CANVAS_REQUEST", "Invalid canvas request")
var ErrCanvasConflict = infraerrors.Conflict("CANVAS_VERSION_CONFLICT", "Group membership changed; reload before saving")

func (c CanvasChanges) Validate() error {
	if len(c.Operations) == 0 || len(c.Operations) > 1000 {
		return ErrCanvasInvalid
	}
	seen := map[int64]bool{}
	for _, op := range c.Operations {
		if op.GroupID <= 0 || c.Versions[op.GroupID] == "" {
			return ErrCanvasInvalid
		}
		seen[op.GroupID] = true
		switch op.Type {
		case "add", "remove":
			if op.AccountID <= 0 || op.AccountIDs != nil {
				return ErrCanvasInvalid
			}
		case "reorder":
			if op.AccountID != 0 || op.AccountIDs == nil {
				return ErrCanvasInvalid
			}
		default:
			return ErrCanvasInvalid
		}
	}
	if len(seen) != len(c.Versions) {
		return ErrCanvasInvalid
	}
	return nil
}

type CanvasStore interface {
	ReadCanvas(context.Context, CanvasQuery) (json.RawMessage, error)
	SaveCanvas(context.Context, CanvasChanges, bool) (map[int64]string, error)
}

func (s *adminServiceImpl) ReadCanvas(ctx context.Context, q CanvasQuery) (json.RawMessage, error) {
	r, ok := s.accountRepo.(CanvasStore)
	if !ok {
		return nil, errors.New("canvas store unavailable")
	}
	return r.ReadCanvas(ctx, q)
}
func (s *adminServiceImpl) SaveCanvas(ctx context.Context, c CanvasChanges, simple bool) (map[int64]string, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	r, ok := s.accountRepo.(CanvasStore)
	if !ok {
		return nil, errors.New("canvas store unavailable")
	}
	return r.SaveCanvas(ctx, c, simple)
}
