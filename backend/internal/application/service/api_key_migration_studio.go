package service

import "context"

func (s *APIKeyService) ClaimMigratedMediaStudioKey(ctx context.Context, userID, groupID int64) (*APIKey, error) {
	repo, ok := s.apiKeyRepo.(interface {
		ClaimMigratedMediaStudioKey(context.Context, int64, int64) (*APIKey, error)
	})
	if !ok {
		return nil, nil
	}
	return repo.ClaimMigratedMediaStudioKey(ctx, userID, groupID)
}
