package service

import (
	"context"
	"fmt"
)

// ChannelMonitorViewerScope restricts authenticated monitor views to monitors
// whose passive target the viewer may use. A nil scope is unrestricted.
type ChannelMonitorViewerScope struct {
	AllowedGroupIDs map[int64]struct{}
}

// NewChannelMonitorViewerScope builds a scope from the viewer's available groups.
func NewChannelMonitorViewerScope(groupIDs []int64) *ChannelMonitorViewerScope {
	allowed := make(map[int64]struct{}, len(groupIDs))
	for _, id := range groupIDs {
		if id > 0 {
			allowed[id] = struct{}{}
		}
	}
	return &ChannelMonitorViewerScope{AllowedGroupIDs: allowed}
}

// channelMonitorScopeResolver memoizes channel -> group lookups for one request.
type channelMonitorScopeResolver struct {
	svc           *ChannelMonitorService
	scope         *ChannelMonitorViewerScope
	channelGroups map[int64][]int64
}

func (s *ChannelMonitorService) newScopeResolver(scope *ChannelMonitorViewerScope) *channelMonitorScopeResolver {
	return &channelMonitorScopeResolver{svc: s, scope: scope, channelGroups: map[int64][]int64{}}
}

// visible reports whether the scoped viewer may see monitor m. Active monitors
// probe an external endpoint and have no group target, so they stay visible.
func (r *channelMonitorScopeResolver) visible(ctx context.Context, m *ChannelMonitor) (bool, error) {
	if r.scope == nil || m == nil {
		return true, nil
	}
	if m.GroupID != nil {
		_, ok := r.scope.AllowedGroupIDs[*m.GroupID]
		return ok, nil
	}
	if m.ChannelID == nil {
		return true, nil
	}
	groups, ok := r.channelGroups[*m.ChannelID]
	if !ok {
		if r.svc.channelRepo == nil {
			return false, nil
		}
		loaded, err := r.svc.channelRepo.GetGroupIDs(ctx, *m.ChannelID)
		if err != nil {
			return false, fmt.Errorf("load channel monitor channel groups: %w", err)
		}
		groups = loaded
		r.channelGroups[*m.ChannelID] = groups
	}
	for _, id := range groups {
		if _, allowed := r.scope.AllowedGroupIDs[id]; allowed {
			return true, nil
		}
	}
	return false, nil
}

// Filter before aggregation to avoid loading out-of-scope results or re-reading
// a monitor after its target has been authorized.
func (s *ChannelMonitorService) visibleMonitors(ctx context.Context, scope *ChannelMonitorViewerScope) ([]*ChannelMonitor, error) {
	monitors, err := s.repo.ListEnabled(ctx)
	if err != nil {
		return nil, fmt.Errorf("list enabled monitors: %w", err)
	}
	if scope == nil {
		return monitors, nil
	}
	resolver := s.newScopeResolver(scope)
	visible := make([]*ChannelMonitor, 0, len(monitors))
	for _, m := range monitors {
		ok, err := resolver.visible(ctx, m)
		if err != nil {
			return nil, err
		}
		if ok {
			visible = append(visible, m)
		}
	}
	return visible, nil
}
