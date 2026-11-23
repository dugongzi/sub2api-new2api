-- 分组级 OpenAI Fast 策略：强制网关请求使用 service_tier=priority。
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS force_openai_fast BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN groups.force_openai_fast IS
    '是否强制此 OpenAI/Composite 分组请求使用 service_tier=priority（在全局 Fast/Flex 策略之前生效）';
