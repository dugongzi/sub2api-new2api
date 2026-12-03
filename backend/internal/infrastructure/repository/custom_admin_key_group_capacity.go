package repository

import (
	"context"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	groupent "github.com/DR-lin-eng/sub2api-no2api/ent/group"
	dbpredicate "github.com/DR-lin-eng/sub2api-no2api/ent/predicate"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
)

// ListScopedAdminCapacityGroupIDs 先在数据库内限定分组，再查询账户与实时容量。
//
// 本地适配：W 用 group.ByID() 排序，本地 ent 版本无该 order option，
// 改用 dbent.Asc(groupent.FieldID)（与本地 group_repo.go 既有写法一致）。
func (r *groupRepository) ListScopedAdminCapacityGroupIDs(ctx context.Context) ([]int64, error) {
	p := adminaccess.FromContext(ctx)
	if p == nil {
		return nil, infraerrors.Forbidden("SCOPED_GROUP_CAPACITY_FORBIDDEN", "缺少受限身份")
	}
	alternatives := []dbpredicate.Group{}
	for _, rule := range p.Policy.RulesFor("groups.capacity.read") {
		terms := []dbpredicate.Group{groupent.IDGT(0)}
		if !rule.AllGroups {
			if len(rule.GroupIDs) == 0 {
				continue
			}
			terms = append(terms, groupent.IDIn(rule.GroupIDs...))
		}
		if len(rule.Platforms) > 0 {
			terms = append(terms, groupent.PlatformIn(rule.Platforms...))
		}
		alternatives = append(alternatives, groupent.And(terms...))
	}
	if len(alternatives) == 0 {
		return []int64{}, nil
	}
	return r.client.Group.Query().Where(groupent.DeletedAtIsNil(), groupent.StatusEQ(service.StatusActive), groupent.Or(alternatives...)).Order(dbent.Asc(groupent.FieldID)).IDs(ctx)
}
