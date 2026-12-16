package service

import "context"

func (s *AccountUsageService) GetUsageForAccount(ctx context.Context, account *Account, force ...bool) (*UsageInfo, error) {
	return s.getUsageForAccount(ctx, account, len(force) > 0 && force[0])
}
