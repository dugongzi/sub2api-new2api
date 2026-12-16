-- Converge databases that already applied 389 and preserve all providers
-- accepted by 253, plus antigravity and ollama_cloud from 389. No row changes.
ALTER TABLE channel_monitors
    DROP CONSTRAINT IF EXISTS channel_monitors_provider_check;
ALTER TABLE channel_monitors
    ADD CONSTRAINT channel_monitors_provider_check CHECK (provider IN (
        'openai', 'anthropic', 'gemini', 'grok', 'antigravity',
        'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go',
        'ollama_cloud', 'multimodal'
    ));
ALTER TABLE channel_monitor_request_templates
    DROP CONSTRAINT IF EXISTS channel_monitor_request_templates_provider_check;
ALTER TABLE channel_monitor_request_templates
    ADD CONSTRAINT channel_monitor_request_templates_provider_check CHECK (provider IN (
        'openai', 'anthropic', 'gemini', 'grok', 'antigravity',
        'kimi', 'zhipu', 'deepseek', 'minimax', 'opencode_go',
        'ollama_cloud', 'multimodal'
    ));
