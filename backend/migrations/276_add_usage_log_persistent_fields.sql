-- 上游 v0.2.24 用量持久化字段（本地编号顺延自 275）。
-- native_compaction_v2：请求在运行时被识别为原生 OpenAI 远端压缩 v2 时为 true。
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS native_compaction_v2 BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN usage_logs.native_compaction_v2 IS
    'True only when the request was identified at runtime as native OpenAI remote compaction v2';

-- requested_reasoning_effort：策略改写与模型族重映射之前的客户端请求值。
-- NULL 表示历史行或请求未声明 effort。PostgreSQL 11+ 元数据变更，不重写分区大表。
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS requested_reasoning_effort VARCHAR(20);

-- upstream_request_id：直接上游响应头声明的请求标识，头名由账户
-- extra.upstream_request_id_header 指定。NULL 表示历史行、WS 轮次或该路径无该标识。
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS upstream_request_id VARCHAR(128);
