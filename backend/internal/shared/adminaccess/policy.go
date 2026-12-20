// Package adminaccess 定义管理密钥的显式授权，不依赖 HTTP 或数据库实现。
package adminaccess

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"
)

const (
	MaxRules         = 32
	MaxRuleGroupIDs  = 1000
	MaxRuleTypes     = 32
	MaxRulePlatforms = 64
	MaxAllowedIPs    = 100
)

type Rule struct {
	Permissions      []string `json:"permissions"`
	GroupIDs         []int64  `json:"group_ids"`
	AllGroups        bool     `json:"all_groups"`
	IncludeUngrouped bool     `json:"include_ungrouped"`
	AccountTypes     []string `json:"account_types"`
	Platforms        []string `json:"platforms"`
}

type Policy struct {
	FullAccess        bool     `json:"full_access,omitempty"`
	Rules             []Rule   `json:"rules"`
	GlobalPermissions []string `json:"global_permissions"`
}

type Principal struct {
	KeyID     string
	KeyName   string
	CreatorID int64
	Policy    Policy
}

type Account struct {
	ID       int64
	GroupIDs []int64
	Type     string
	Platform string
}

type principalContextKey struct{}

func WithPrincipal(ctx context.Context, principal *Principal) context.Context {
	return context.WithValue(ctx, principalContextKey{}, principal)
}

func FromContext(ctx context.Context) *Principal {
	if ctx == nil {
		return nil
	}
	principal, _ := ctx.Value(principalContextKey{}).(*Principal)
	return principal
}

// RestrictedFromContext 只返回需要资源限制和响应裁剪的密钥。
// 全权密钥仍保留原 Principal，供审计、限流和幂等隔离使用。
func RestrictedFromContext(ctx context.Context) *Principal {
	principal := FromContext(ctx)
	if principal != nil && !principal.Policy.FullAccess {
		return principal
	}
	return nil
}

// Matches 保持分组、类型和平台在同一规则中匹配，不拆开合并授权条件。
func (r Rule) Matches(a Account) bool {
	if !slices.Contains(r.AccountTypes, a.Type) || (len(r.Platforms) > 0 && !slices.Contains(r.Platforms, a.Platform)) {
		return false
	}
	if len(a.GroupIDs) == 0 {
		return r.IncludeUngrouped
	}
	for _, id := range a.GroupIDs {
		if id > 0 && (r.AllGroups || slices.Contains(r.GroupIDs, id)) {
			return true
		}
	}
	return false
}

func (p Policy) RulesFor(permission string) []Rule {
	rules := make([]Rule, 0)
	for _, r := range p.Rules {
		if slices.Contains(r.Permissions, permission) {
			rules = append(rules, r)
		}
	}
	return rules
}

func (p Policy) AllowsAccount(permission string, a Account) bool {
	for _, r := range p.RulesFor(permission) {
		if r.Matches(a) {
			return true
		}
	}
	return false
}

// AllowsPlacement 要求一条规则同时覆盖账户类型、平台和全部创建目标分组。
func (p Policy) AllowsPlacement(permission string, a Account) bool {
	for _, r := range p.RulesFor(permission) {
		if r.AllowsPlacement(a) {
			return true
		}
	}
	return false
}

// AllowsPlacement validates all target groups without combining rules.
func (r Rule) AllowsPlacement(a Account) bool {
	return r.Matches(a) && !slices.ContainsFunc(a.GroupIDs, func(id int64) bool {
		return id <= 0 || (!r.AllGroups && !slices.Contains(r.GroupIDs, id))
	})
}

// AllowsGroup 只有当前账户及目标分组在同一授权规则内，才能调整该关联。
func (p Policy) AllowsGroup(permission string, a Account, groupID int64) bool {
	if groupID <= 0 {
		return false
	}
	for _, r := range p.RulesFor(permission) {
		if r.Matches(a) && (r.AllGroups || slices.Contains(r.GroupIDs, groupID)) {
			return true
		}
	}
	return false
}

// AllowsGroupConfig 只授权显式勾选的分组配置动作；账户类型不适用于整个分组的配置。
// 分组与平台仍须命中同一规则，不能从不同规则拼接授权。
func (p Policy) AllowsGroupConfig(permission string, id int64, platform string) bool {
	if id <= 0 {
		return false
	}
	for _, r := range p.RulesFor(permission) {
		if (r.AllGroups || slices.Contains(r.GroupIDs, id)) && (len(r.Platforms) == 0 || slices.Contains(r.Platforms, platform)) {
			return true
		}
	}
	return false
}

// Clone isolates all mutable policy data from the caller and stored snapshots.
func (p Policy) Clone() Policy {
	out := p
	out.GlobalPermissions = slices.Clone(p.GlobalPermissions)
	out.Rules = slices.Clone(p.Rules)
	for i := range out.Rules {
		r := &out.Rules[i]
		r.Permissions = slices.Clone(r.Permissions)
		r.GroupIDs = slices.Clone(r.GroupIDs)
		r.AccountTypes = slices.Clone(r.AccountTypes)
		r.Platforms = slices.Clone(r.Platforms)
	}
	return out
}

func normalizeTokens(values []string) []string {
	out := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if !slices.Contains(out, value) {
			out = append(out, value)
		}
	}
	return out
}

// Normalize checks submitted sizes before removing duplicates. Missing account
// types still grant no account permissions, including for all_groups.
func (p *Policy) Normalize() error {
	if p == nil {
		return nil
	}
	if err := validatePolicySize(*p); err != nil {
		return err
	}
	out := p.Clone()
	for i := range out.Rules {
		r := &out.Rules[i]
		slices.Sort(r.GroupIDs)
		r.GroupIDs = slices.Compact(r.GroupIDs)
		r.AccountTypes = normalizeTokens(r.AccountTypes)
		r.Platforms = normalizeTokens(r.Platforms)
	}
	if err := ValidatePolicy(out); err != nil {
		return err
	}
	*p = out
	return nil
}

func validatePolicySize(p Policy) error {
	if len(p.Rules) > MaxRules || len(p.GlobalPermissions) > 128 {
		return fmt.Errorf("授权规则数量超过限制")
	}
	for _, r := range p.Rules {
		if len(r.Permissions) > 64 || len(r.GroupIDs) > MaxRuleGroupIDs || len(r.AccountTypes) > MaxRuleTypes || len(r.Platforms) > MaxRulePlatforms {
			return fmt.Errorf("授权范围超过限制")
		}
	}
	return nil
}

func ValidatePolicy(p Policy) error {
	if err := validatePolicySize(p); err != nil {
		return err
	}
	catalog := make(map[string]string)
	for _, permission := range PermissionCatalog() {
		catalog[permission.ID] = permission.Scope
	}
	for _, permission := range p.GlobalPermissions {
		if catalog[permission] != "global" {
			return fmt.Errorf("无效的全站权限：%s", permission)
		}
	}
	for _, r := range p.Rules {
		if !r.AllGroups && !r.IncludeUngrouped && len(r.GroupIDs) == 0 {
			return fmt.Errorf("授权规则必须选择分组或未分组账户")
		}
		for _, permission := range r.Permissions {
			if catalog[permission] != "account" && catalog[permission] != "group" {
				return fmt.Errorf("无效的资源权限：%s", permission)
			}
		}
		for _, id := range r.GroupIDs {
			if id <= 0 {
				return fmt.Errorf("分组 ID 必须是正整数")
			}
		}
		for _, kind := range r.AccountTypes {
			if !slices.Contains([]string{"oauth", "setup-token", "apikey", "upstream", "bedrock", "service_account"}, kind) {
				return fmt.Errorf("无效的账户类型：%s", kind)
			}
		}
		for _, platform := range r.Platforms {
			if strings.TrimSpace(platform) != platform || platform == "" || len(platform) > 64 || platform == "*" {
				return fmt.Errorf("无效的平台")
			}
		}
	}
	return nil
}

// NormalizeAllowedIPs canonicalizes addresses and masks host bits before storage.
func NormalizeAllowedIPs(values []string) ([]string, error) {
	if len(values) > MaxAllowedIPs {
		return nil, fmt.Errorf("IP 列表超过限制")
	}
	out := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if addr, err := netip.ParseAddr(value); err == nil {
			value = addr.Unmap().String()
		} else if prefix, err := netip.ParsePrefix(value); err == nil {
			if prefix.Addr().Is4In6() {
				if prefix.Bits() < 96 {
					return nil, fmt.Errorf("IPv4 映射前缀不能小于 96 位")
				}
				prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
			}
			value = prefix.Masked().String()
		} else {
			return nil, fmt.Errorf("IP 或 CIDR 无效")
		}
		if !slices.Contains(out, value) {
			out = append(out, value)
		}
	}
	// A supplied but blank list must not silently grant access from every IP.
	if len(values) != 0 && len(out) == 0 {
		return nil, fmt.Errorf("IP 列表仅含空白")
	}
	return out, nil
}

// IPAllowed also accepts legacy unnormalized mapped IPv4 prefixes.
func IPAllowed(allowed []string, ip string) bool {
	if len(allowed) == 0 {
		return true
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, s := range allowed {
		if a, e := netip.ParseAddr(s); e == nil && a.Unmap() == addr {
			return true
		}
		if p, e := netip.ParsePrefix(s); e == nil {
			candidate := addr
			if p.Addr().Is4In6() && addr.Is4() {
				// 使用前缀的映射地址表示，保留原始位数和网段边界。
				candidate = netip.AddrFrom16(addr.As16())
			}
			if p.Contains(candidate) {
				return true
			}
		}
	}
	return false
}
