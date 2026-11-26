package repository

import (
	"context"
	"time"

	dbent "github.com/DR-lin-eng/sub2api-no2api/ent"
	groupent "github.com/DR-lin-eng/sub2api-no2api/ent/group"
	dbpredicate "github.com/DR-lin-eng/sub2api-no2api/ent/predicate"
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/adminaccess"
	infraerrors "github.com/DR-lin-eng/sub2api-no2api/internal/shared/errors"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pagination"
)

// 本地适配：W 用 group.ByID() 排序，本地 ent 版本无该 order option，
// 改用 dbent.Asc(groupent.FieldID)（与 custom_admin_key_group_capacity.go 一致）。

// ScopedAdminUpdateGroupModels 只更新模型白名单。写前在事务内重新校验分组与平台，
// 避免受限密钥借完整分组更新接口改写费率等敏感字段。
func (r *groupRepository) ScopedAdminUpdateGroupModels(ctx context.Context, id int64, cfg service.GroupModelAllowlist) (*service.Group, error) {
	p := adminaccess.FromContext(ctx)
	if p == nil {
		return nil, infraerrors.Forbidden("SCOPED_GROUP_MODELS_FORBIDDEN", "缺少受限身份")
	}
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	txctx := dbent.NewTxContext(ctx, tx)
	row, err := tx.Client().Group.Query().Where(groupent.IDEQ(id), groupent.DeletedAtIsNil()).
		Select(groupent.FieldID, groupent.FieldName, groupent.FieldPlatform, groupent.FieldStatus, groupent.FieldModelAllowlist).
		ForUpdate().Only(txctx)
	if err != nil {
		return nil, translatePersistenceError(err, service.ErrGroupNotFound, nil)
	}
	if !p.Policy.AllowsGroupConfig("groups.models.write", row.ID, row.Platform) {
		return nil, infraerrors.NotFound("SCOPED_GROUP_NOT_FOUND", "分组不存在")
	}
	if _, err = tx.Client().Group.Update().Where(groupent.IDEQ(id), groupent.DeletedAtIsNil()).
		SetModelAllowlist(service.DomainGroupModelAllowlist(cfg)).SetUpdatedAt(time.Now()).Save(txctx); err != nil {
		return nil, err
	}
	if err = enqueueSchedulerOutbox(txctx, tx.Client(), service.SchedulerOutboxEventGroupChanged, nil, &id, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &service.Group{ID: row.ID, Name: row.Name, Platform: row.Platform, Status: row.Status, ModelAllowlist: cfg}, nil
}

// ScopedAdminListGroupModels 在数据库内过滤范围，分页和总数均只包含已授权分组。
func (r *groupRepository) ScopedAdminListGroupModels(ctx context.Context, params pagination.PaginationParams, all bool, platform, status, search string) ([]service.Group, int64, error) {
	p := adminaccess.FromContext(ctx)
	if p == nil {
		return nil, 0, infraerrors.Forbidden("SCOPED_GROUP_MODELS_FORBIDDEN", "缺少受限身份")
	}
	alternatives := []dbpredicate.Group{}
	rules := append(p.Policy.RulesFor("groups.models.read"), p.Policy.RulesFor("groups.list.read")...)
	for _, rule := range rules {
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
		return []service.Group{}, 0, nil
	}
	q := r.client.Group.Query().Where(groupent.DeletedAtIsNil(), groupent.Or(alternatives...))
	if platform != "" {
		q.Where(groupent.PlatformEQ(platform))
	}
	if status != "" {
		q.Where(groupent.StatusEQ(status))
	}
	if search != "" {
		q.Where(groupent.NameContainsFold(search))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	q.Select(groupent.FieldID, groupent.FieldName, groupent.FieldPlatform, groupent.FieldStatus).Order(dbent.Asc(groupent.FieldID))
	if !all {
		q.Offset(params.Offset()).Limit(params.Limit())
	}
	rows, err := q.All(ctx)
	if err != nil {
		return nil, 0, err
	}
	result := make([]service.Group, 0, len(rows))
	modelIDs := make([]int64, 0, len(rows))
	modelIndexes := make(map[int64]int)
	for _, row := range rows {
		result = append(result, service.Group{ID: row.ID, Name: row.Name, Platform: row.Platform, Status: row.Status})
		if p.Policy.AllowsGroupConfig("groups.models.read", row.ID, row.Platform) {
			modelIDs = append(modelIDs, row.ID)
			modelIndexes[row.ID] = len(result) - 1
		}
	}
	// 仅为独立模型读取权限允许的行加载配置，基本列表不读取模型或费率。
	if len(modelIDs) > 0 {
		models, err := r.client.Group.Query().Where(groupent.IDIn(modelIDs...), groupent.DeletedAtIsNil()).
			Select(groupent.FieldID, groupent.FieldModelAllowlist).All(ctx)
		if err != nil {
			return nil, 0, err
		}
		for _, model := range models {
			result[modelIndexes[model.ID]].ModelAllowlist = service.GroupModelAllowlistFromDomain(model.ModelAllowlist)
		}
	}
	return result, int64(total), nil
}
