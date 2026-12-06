package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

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
	// Models is the "models" operation's per-membership allowlist; empty clears it.
	Models []string `json:"models,omitempty"`
}

// Limits for a membership model allowlist.
const (
	canvasMaxMembershipModels = 200
	canvasMaxModelNameLength  = 200
)

// NormalizeMembershipModels trims, drops empties and de-duplicates a membership allowlist
// case-insensitively (matching is case-insensitive) while keeping its order. A pattern of
// only * allows everything, so a list holding one means "inherit" and normalizes to empty.
// ok is false when it exceeds the limits.
func NormalizeMembershipModels(models []string) ([]string, bool) {
	out := make([]string, 0, len(models))
	seen := make(map[string]bool, len(models))
	for _, model := range models {
		model = strings.TrimSpace(model)
		key := strings.ToLower(model)
		if model == "" || seen[key] {
			continue
		}
		if len(model) > canvasMaxModelNameLength {
			return nil, false
		}
		if strings.Trim(model, "*") == "" {
			return []string{}, true
		}
		seen[key] = true
		out = append(out, model)
	}
	return out, len(out) <= canvasMaxMembershipModels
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
			if op.AccountID <= 0 || op.AccountIDs != nil || op.Models != nil {
				return ErrCanvasInvalid
			}
		case "models":
			if op.AccountID <= 0 || op.AccountIDs != nil {
				return ErrCanvasInvalid
			}
			if _, ok := NormalizeMembershipModels(op.Models); !ok {
				return ErrCanvasInvalid
			}
		case "reorder":
			if op.AccountID != 0 || op.AccountIDs == nil || op.Models != nil {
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
