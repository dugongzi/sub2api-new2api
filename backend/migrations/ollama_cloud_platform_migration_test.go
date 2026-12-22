package migrations

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// ollamaCloudMonitorProviderMigrationFile 把 ollama_cloud 加入渠道监控 provider 白名单。
// 配额和复合路由约束由 402 扩展，403 验证。
const ollamaCloudMonitorProviderMigrationFile = "389_ollama_cloud_channel_monitor_provider.sql"

// dmlStatementPattern 匹配 DML 关键字。
var dmlStatementPattern = regexp.MustCompile(`(?i)\b(insert|update|delete|merge|truncate|copy|upsert)\b`)

// stripSQLLineComments 去掉 "--" 行注释，只对可执行语句做结构校验。
func stripSQLLineComments(content string) string {
	var b strings.Builder
	for _, line := range strings.Split(content, "\n") {
		if idx := strings.Index(line, "--"); idx >= 0 {
			line = line[:idx]
		}
		_, _ = b.WriteString(line)
		_, _ = b.WriteString("\n")
	}
	return b.String()
}

// executableSQL 返回去掉注释并归一化空白后的 SQL。
func executableSQL(content []byte) string {
	return strings.Join(strings.Fields(stripSQLLineComments(string(content))), " ")
}

// 389 只重建两张监控表的 provider CHECK，390 另行恢复 multimodal。
func TestOllamaCloudMonitorProviderMigration(t *testing.T) {
	content, err := FS.ReadFile(ollamaCloudMonitorProviderMigrationFile)
	require.NoError(t, err)
	sql := executableSQL(content)

	require.Contains(t, sql, "channel_monitors_provider_check")
	require.Contains(t, sql, "channel_monitor_request_templates_provider_check")
	require.NotContains(t, sql, "user_platform_quotas")
	require.NotContains(t, sql, "composite_model_routes")

	require.Equal(t, 2, strings.Count(sql, "ADD CONSTRAINT"), "389 只应重建两个监控表约束")
	require.Equal(t, 2, strings.Count(sql,
		"CHECK (provider IN ('openai', 'anthropic', 'gemini', 'grok', 'antigravity', 'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go', 'ollama_cloud'))"),
		"两张监控表应重建为同一个 provider 集合（不含 typesafe）")

	// 幂等守卫：约束已含 ollama_cloud 时跳过重建。
	require.Contains(t, sql, "position('ollama_cloud' IN monitor_constraint_def) = 0")
	require.Contains(t, sql, "position('ollama_cloud' IN template_constraint_def) = 0")

	require.NotContains(t, sql, "NOT VALID", "provider CHECK 必须是 validated 约束")
	require.NotRegexp(t, dmlStatementPattern, sql, "389 不得包含 DML 语句")
}

func TestOllamaCloudPlatformConstraintsMigration(t *testing.T) {
	add, err := FS.ReadFile("402_ollama_cloud_platform_constraints.sql")
	require.NoError(t, err)
	validate, err := FS.ReadFile("403_validate_ollama_cloud_platform_constraints.sql")
	require.NoError(t, err)
	ddl, checks := executableSQL(add), executableSQL(validate)
	require.Equal(t, 2, strings.Count(ddl, "NOT VALID"))
	require.NotContains(t, ddl, "VALIDATE CONSTRAINT")
	require.NotContains(t, checks, "ADD CONSTRAINT")
	for _, name := range []string{"user_platform_quotas_platform_check", "composite_model_routes_target_platform_check"} {
		require.Contains(t, ddl, "ADD CONSTRAINT "+name)
		require.Contains(t, checks, "VALIDATE CONSTRAINT "+name)
	}
	require.NotRegexp(t, dmlStatementPattern, ddl+" "+checks)
}
