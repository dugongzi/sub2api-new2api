package service

import (
	"context"

	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/ctxkey"
)

// MembershipModelAllowlist returns the account's model narrowing inside groupID. It is
// enabled only when that membership lists models; otherwise the account serves in the
// group whatever it supports on its own.
func (a *Account) MembershipModelAllowlist(groupID int64) GroupModelAllowlist {
	if a == nil || groupID <= 0 {
		return GroupModelAllowlist{}
	}
	for _, membership := range a.AccountGroups {
		if membership.GroupID == groupID && len(membership.Models) > 0 {
			return GroupModelAllowlist{Enabled: true, Models: membership.Models}
		}
	}
	return GroupModelAllowlist{}
}

// MembershipAllowsModel reports whether the account may serve the client-requested model
// inside the scheduling group. Matching follows the group allowlist: anchored,
// case-insensitive, * as wildcard, on the model name the client wrote. A nil group or an
// empty model is not narrowed.
func (a *Account) MembershipAllowsModel(groupID *int64, requestedModel string) bool {
	if groupID == nil {
		return true
	}
	return a.MembershipModelAllowlist(*groupID).Allows(requestedModel)
}

// membershipAllowsModelInContext narrows by the scheduling group carried in ctx (set by
// the gateway's withGroupContext). Without a group in ctx nothing is narrowed.
func membershipAllowsModelInContext(ctx context.Context, account *Account, requestedModel string) bool {
	if ctx == nil || account == nil {
		return true
	}
	group, ok := ctx.Value(ctxkey.Group).(*Group)
	if !ok || group == nil || group.ID <= 0 {
		return true
	}
	return account.MembershipModelAllowlist(group.ID).Allows(requestedModel)
}
