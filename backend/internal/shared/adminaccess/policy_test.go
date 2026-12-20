//go:build unit

package adminaccess

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScopedAdminPolicyDefaultDeny(t *testing.T) {
	selectedGroupsOnly := Policy{Rules: []Rule{{GroupIDs: []int64{1}, AccountTypes: []string{"oauth"}}}}
	for _, policy := range []Policy{{}, selectedGroupsOnly} {
		for _, route := range []struct{ method, path string }{
			{"GET", "/api/v1/admin/accounts"}, {"GET", "/api/v1/admin/accounts/:id"},
			{"PUT", "/api/v1/admin/settings"}, {"GET", "/api/v1/admin/users"},
			{"POST", "/api/v1/admin/payment/orders/:id/refund"},
			{"POST", "/api/v1/admin/settings/admin-api-keys"},
		} {
			require.False(t, RouteAllowed(policy, route.method, route.path), route.path)
		}
	}
}

func TestScopedAdminModelPermissionsAreIndependent(t *testing.T) {
	write := Policy{Rules: []Rule{{Permissions: []string{"accounts.models.write"}, GroupIDs: []int64{1}, AccountTypes: []string{"oauth"}}}}
	read := Policy{GlobalPermissions: []string{"models.defaults.read"}}
	require.NoError(t, ValidatePolicy(write))
	require.NoError(t, ValidatePolicy(read))
	require.True(t, RouteAllowed(write, "PUT", "/api/v1/admin/accounts/:id"))
	for _, path := range []string{"/api/v1/admin/accounts/antigravity/default-model-mapping"} {
		require.True(t, RouteAllowed(read, "GET", path))
		require.False(t, RouteAllowed(write, "GET", path))
		require.False(t, RouteAllowed(Policy{}, "GET", path))
	}
	for _, policy := range []Policy{write, read} {
		require.False(t, RouteAllowed(policy, "PUT", "/api/v1/admin/model-catalog/:platform"))
		require.False(t, RouteAllowed(policy, "DELETE", "/api/v1/admin/model-catalog/:platform"))
		require.False(t, RouteAllowed(policy, "GET", "/api/v1/admin/accounts/:id/models"))
		require.False(t, RouteAllowed(policy, "POST", "/api/v1/admin/accounts/:id/models/sync-upstream"))
	}
}

func TestScopedAdminPolicyAccountRulesNeverCrossProduct(t *testing.T) {
	p := Policy{Rules: []Rule{
		{Permissions: []string{"accounts.read", "accounts.refresh"}, GroupIDs: []int64{1}, AccountTypes: []string{"oauth"}, Platforms: []string{"openai"}},
		{Permissions: []string{"accounts.read"}, GroupIDs: []int64{2}, AccountTypes: []string{"apikey"}},
	}}
	for _, tc := range []struct {
		name, permission string
		account          Account
		allowed          bool
	}{
		{"组内OAuth", "accounts.refresh", Account{GroupIDs: []int64{1}, Type: "oauth", Platform: "openai"}, true},
		{"共享账户任一组匹配", "accounts.refresh", Account{GroupIDs: []int64{1, 9}, Type: "oauth", Platform: "openai"}, true},
		{"其他类型拒绝", "accounts.refresh", Account{GroupIDs: []int64{1}, Type: "apikey", Platform: "openai"}, false},
		{"其他组拒绝", "accounts.refresh", Account{GroupIDs: []int64{9}, Type: "oauth", Platform: "openai"}, false},
		{"其他平台拒绝", "accounts.refresh", Account{GroupIDs: []int64{1}, Type: "oauth", Platform: "anthropic"}, false},
		{"不能借另一规则提权", "accounts.refresh", Account{GroupIDs: []int64{2}, Type: "apikey", Platform: "openai"}, false},
		{"setup-token不能冒充OAuth", "accounts.read", Account{GroupIDs: []int64{1}, Type: "setup-token", Platform: "openai"}, false},
		{"未分组默认拒绝", "accounts.read", Account{Type: "oauth", Platform: "openai"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.allowed, p.AllowsAccount(tc.permission, tc.account)) })
	}
	require.True(t, RouteAllowed(p, "GET", "/api/v1/admin/accounts"))
	require.False(t, RouteAllowed(p, "DELETE", "/api/v1/admin/accounts/:id"))
	require.False(t, RouteAllowed(p, "GET", "/api/v1/admin/groups"))
	require.False(t, RouteAllowed(p, "POST", "/api/v1/admin/openai/refresh-token"))
}

func TestScopedAdminPolicyGroupChanges(t *testing.T) {
	a := Account{GroupIDs: []int64{1, 2}, Type: "oauth", Platform: "openai"}
	p := Policy{Rules: []Rule{{Permissions: []string{"accounts.groups"}, GroupIDs: []int64{1, 3}, AccountTypes: []string{"oauth"}}}}
	require.True(t, p.AllowsGroup("accounts.groups", a, 1))
	require.True(t, p.AllowsGroup("accounts.groups", a, 3))
	require.False(t, p.AllowsGroup("accounts.groups", a, 2))
	require.False(t, p.AllowsGroup("accounts.groups", Account{GroupIDs: []int64{2}, Type: "oauth"}, 1))
	require.False(t, p.AllowsGroup("accounts.groups", a, 0))
}

func TestScopedAdminPolicyExplicitAllAndUngrouped(t *testing.T) {
	p := Policy{Rules: []Rule{{Permissions: []string{"accounts.read"}, AllGroups: true, AccountTypes: []string{"oauth"}}}}
	require.True(t, p.AllowsAccount("accounts.read", Account{GroupIDs: []int64{999}, Type: "oauth"}))
	require.False(t, p.AllowsAccount("accounts.read", Account{Type: "oauth"}))
	p.Rules[0].IncludeUngrouped = true
	require.True(t, p.AllowsAccount("accounts.read", Account{Type: "oauth"}))
	p.Rules[0].AccountTypes = nil
	require.False(t, p.AllowsAccount("accounts.read", Account{Type: "oauth"}))
}

func TestScopedAdminPolicyValidationAndGlobalIsolation(t *testing.T) {
	require.NoError(t, ValidatePolicy(Policy{}))
	for _, p := range []Policy{
		{GlobalPermissions: []string{"*"}}, {GlobalPermissions: []string{"accounts.read"}},
		{Rules: []Rule{{Permissions: []string{"users.read"}}}},
		{Rules: []Rule{{Permissions: []string{"accounts.read"}, GroupIDs: []int64{-1}}}},
		{Rules: []Rule{{AccountTypes: []string{"future_type"}}}},
	} {
		require.Error(t, ValidatePolicy(p))
	}
	p := Policy{GlobalPermissions: []string{"users.read"}}
	require.NoError(t, ValidatePolicy(p))
	require.True(t, RouteAllowed(p, "GET", "/api/v1/admin/users"))
	require.False(t, RouteAllowed(p, "PUT", "/api/v1/admin/users/:id"))
	require.False(t, RouteAllowed(p, "POST", "/api/v1/admin/users/:id/balance"))
	require.False(t, RouteAllowed(p, "GET", "/api/v1/admin/accounts/:id"))
	all := Policy{}
	for _, perm := range PermissionCatalog() {
		if perm.Scope == "global" {
			all.GlobalPermissions = append(all.GlobalPermissions, perm.ID)
		} else {
			all.Rules = append(all.Rules, Rule{Permissions: []string{perm.ID}, AllGroups: true, IncludeUngrouped: true, AccountTypes: []string{"oauth", "apikey"}})
		}
	}
	for _, path := range []string{"/api/v1/admin/future-endpoint", "/api/v1/admin/settings/admin-api-key/regenerate", "/api/v1/admin/settings/admin-api-keys", "/api/v1/admin/system/restart", "/api/v1/admin/accounts/data", "/api/v1/admin/backups/:id/download-url"} {
		for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
			require.False(t, RouteAllowed(all, method, path), method+" "+path)
		}
	}
}

func TestScopedAdminPrincipalContext(t *testing.T) {
	require.Nil(t, FromContext(context.Background()))
	p := &Principal{KeyID: "key-1", KeyName: "只读"}
	require.Same(t, p, FromContext(WithPrincipal(context.Background(), p)))
}

func TestScopedAdminGroupModelsAreExplicitAndScoped(t *testing.T) {
	p := Policy{Rules: []Rule{
		{Permissions: []string{"groups.models.read"}, GroupIDs: []int64{2}, Platforms: []string{"openai"}},
		{Permissions: []string{"groups.models.write"}, GroupIDs: []int64{3}, Platforms: []string{"anthropic"}},
	}}
	require.NoError(t, ValidatePolicy(p))
	require.True(t, p.AllowsGroupConfig("groups.models.read", 2, "openai"))
	require.False(t, p.AllowsGroupConfig("groups.models.write", 2, "openai"))
	require.False(t, p.AllowsGroupConfig("groups.models.read", 3, "openai"))
	require.False(t, p.AllowsGroupConfig("groups.models.read", 2, "anthropic"))
	require.False(t, p.AllowsGroupConfig("groups.models.read", 0, "openai"))
	require.False(t, p.AllowsAccount("accounts.read", Account{GroupIDs: []int64{2}, Type: "oauth", Platform: "openai"}))
	require.True(t, RouteAllowed(p, "GET", "/api/v1/admin/groups"))
	require.False(t, RouteAllowed(p, "DELETE", "/api/v1/admin/groups/:id"))
	require.Error(t, ValidatePolicy(Policy{GlobalPermissions: []string{"groups.models.write"}}))
}

func TestScopedAdminPolicyNormalizeAndClone(t *testing.T) {
	p := Policy{GlobalPermissions: []string{"users.read"}, Rules: []Rule{{
		Permissions: []string{"accounts.read"}, GroupIDs: []int64{3, 1, 3},
		AccountTypes: []string{" oauth ", "oauth"}, Platforms: []string{" openai ", "openai"},
	}}}
	original := p
	require.NoError(t, p.Normalize())
	require.Equal(t, []int64{3, 1, 3}, original.Rules[0].GroupIDs)
	require.Equal(t, []int64{1, 3}, p.Rules[0].GroupIDs)
	require.Equal(t, []string{"oauth"}, p.Rules[0].AccountTypes)
	require.Equal(t, []string{"openai"}, p.Rules[0].Platforms)
	clone := p.Clone()
	clone.GlobalPermissions[0] = "users.write"
	clone.Rules[0].GroupIDs[0] = 99
	clone.Rules[0].Permissions[0] = "accounts.create"
	clone.Rules[0].Platforms[0] = "gemini"
	clone.Rules[0].AccountTypes[0] = "apikey"
	require.True(t, p.AllowsAccount("accounts.read", Account{GroupIDs: []int64{1}, Type: "oauth", Platform: "openai"}))
	require.Equal(t, "users.read", p.GlobalPermissions[0])
	for _, invalid := range []Policy{
		{Rules: []Rule{{}}},
		{Rules: []Rule{{GroupIDs: []int64{0}}}},
		{Rules: []Rule{{AllGroups: true, Platforms: []string{" * "}}}},
		{Rules: []Rule{{AllGroups: true, AccountTypes: []string{" "}}}},
		{Rules: make([]Rule, MaxRules+1)},
		{Rules: []Rule{{AllGroups: true, GroupIDs: make([]int64, MaxRuleGroupIDs+1)}}},
	} {
		require.Error(t, invalid.Normalize())
	}
}

func TestScopedAdminPolicySingleRulePlacementAndContext(t *testing.T) {
	const create = "accounts.create"
	p := Policy{Rules: []Rule{
		{Permissions: []string{create}, GroupIDs: []int64{1, 2}, AccountTypes: []string{"oauth"}, Platforms: []string{"openai"}},
		{Permissions: []string{create}, GroupIDs: []int64{3}, AccountTypes: []string{"oauth"}},
	}}
	require.NoError(t, p.Normalize())
	a := Account{GroupIDs: []int64{1, 2}, Type: "oauth", Platform: "openai"}
	require.True(t, p.AllowsPlacement(create, a))
	a.GroupIDs = []int64{1, 3}
	require.False(t, p.AllowsPlacement(create, a))
	a.GroupIDs = nil
	require.False(t, p.AllowsPlacement(create, a))
	p.Rules[0].AllGroups = true
	a.GroupIDs = []int64{0, -1}
	require.False(t, p.AllowsAccount(create, a))
	require.False(t, p.AllowsPlacement(create, a))
	empty := &Principal{}
	require.Same(t, empty, RestrictedFromContext(WithPrincipal(t.Context(), empty)))
	require.Nil(t, RestrictedFromContext(WithPrincipal(t.Context(), &Principal{Policy: Policy{FullAccess: true}})))
	require.Nil(t, RestrictedFromContext(t.Context()))
	require.False(t, empty.Policy.AllowsAccount(create, a))
	require.False(t, empty.Policy.AllowsPlacement(create, a))
	require.False(t, empty.Policy.AllowsGroupConfig("groups.models.read", 1, "openai"))
}

func TestScopedAdminPolicyIPBoundary(t *testing.T) {
	ips, err := NormalizeAllowedIPs([]string{
		" 192.0.2.10 ", "::ffff:192.0.2.11", "198.51.100.7/24", "2001:db8::/32", "",
		"::ffff:198.51.100.2/120", "192.0.2.10",
	})
	require.NoError(t, err)
	require.Equal(t, []string{"192.0.2.10", "192.0.2.11", "198.51.100.0/24", "2001:db8::/32"}, ips)
	for _, ip := range []string{"192.0.2.10", "::ffff:192.0.2.11", "198.51.100.200", "2001:db8::1"} {
		require.True(t, IPAllowed(ips, ip))
	}
	require.False(t, IPAllowed(ips, "203.0.113.1"))
	require.False(t, IPAllowed(ips, "not-an-ip"))
	require.True(t, IPAllowed(nil, "not-an-ip"))
	for _, invalid := range [][]string{{"example.com"}, {" "}, {"::ffff:192.0.2.11/95"}, make([]string, MaxAllowedIPs+1)} {
		_, err = NormalizeAllowedIPs(invalid)
		require.Error(t, err)
	}
}
