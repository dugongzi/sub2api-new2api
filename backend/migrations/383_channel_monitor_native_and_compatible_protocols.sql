-- Preserve native probe behavior for non-OpenAI providers and enable both compatible protocols.
ALTER TABLE channel_monitors DROP CONSTRAINT IF EXISTS channel_monitors_api_mode_check;
ALTER TABLE channel_monitor_request_templates DROP CONSTRAINT IF EXISTS channel_monitor_templates_api_mode_check;
ALTER TABLE channel_monitor_request_templates DROP CONSTRAINT IF EXISTS channel_monitor_request_templates_api_mode_check;

UPDATE channel_monitors
SET api_mode = 'native'
WHERE provider <> 'openai' AND api_mode = 'chat_completions';
UPDATE channel_monitor_request_templates
SET api_mode = 'native'
WHERE provider <> 'openai' AND api_mode = 'chat_completions';

ALTER TABLE channel_monitors ADD CONSTRAINT channel_monitors_api_mode_check
    CHECK (api_mode IN ('native', 'chat_completions', 'responses'));
ALTER TABLE channel_monitor_request_templates ADD CONSTRAINT channel_monitor_request_templates_api_mode_check
    CHECK (api_mode IN ('native', 'chat_completions', 'responses'));
