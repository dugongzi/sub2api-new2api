-- Add Command Code and Cline as first-class account, group, quota, and
-- composite-routing platforms. Every replacement is a widening superset for
-- rolling upgrades; existing rows remain unchanged.
--
-- 渠道监控（channel_monitors / channel_monitor_request_templates）的 provider
-- 枚举不在此轮放宽：管理端监控页尚未接入这两个平台，此处放宽会制造
-- 「后端可选但前端无入口」的不一致，留待监控侧接入时单独处理。
ALTER TABLE user_platform_quotas
    DROP CONSTRAINT IF EXISTS user_platform_quotas_platform_check;

ALTER TABLE user_platform_quotas
    ADD CONSTRAINT user_platform_quotas_platform_check
    CHECK (platform IN (
        'anthropic', 'openai', 'gemini', 'antigravity', 'grok',
        'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go', 'typesafe',
        'multimodal', 'command_code', 'cline'
    ));

ALTER TABLE composite_model_routes
    DROP CONSTRAINT IF EXISTS composite_model_routes_target_platform_check;

ALTER TABLE composite_model_routes
    ADD CONSTRAINT composite_model_routes_target_platform_check
    CHECK (target_platform IN (
        'anthropic', 'openai', 'gemini', 'antigravity', 'grok',
        'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go', 'typesafe',
        'multimodal', 'command_code', 'cline'
    ));
