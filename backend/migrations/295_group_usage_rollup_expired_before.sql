-- 分组用量日汇总的过期下界 expired_before。
-- 借鉴 W 251_group_usage_rollup_nonblocking_build.sql:8-13 的 expired_before 列（TIMESTAMPTZ，与 W 一致：
-- 保留期清理推进到服务端配置时区的自然日零点，早于该时刻的 usage_logs 已超出保留期，
-- 不属于任何可读日桶，其删除/修改不触发失效）。
-- L 有意不采用 W 251 的其余部分：building_until / build_dirty_from 三段式重建、
-- apply_group_usage_rollup_invalidation / invalidate_group_usage_rollups_at 函数以及触发器对状态行加 key-share 行锁的全面重写。
-- 偏差：L 223 的当天分支（pg_advisory_xact_lock_shared，不读不锁状态行）原样保留；
-- 只有历史日期分支以普通 SELECT（不加行锁）读取 expired_before。expired_before 只增不减，
-- 读到旧值只会多失效，不会漏失效。

ALTER TABLE usage_group_rollup_state
    ADD COLUMN IF NOT EXISTS expired_before TIMESTAMPTZ NOT NULL DEFAULT TIMESTAMPTZ '1970-01-01 00:00:00+00';

COMMENT ON COLUMN usage_group_rollup_state.expired_before IS '早于该时刻的 usage_logs 已超出保留期，不计入分组日汇总，也不触发失效。';

CREATE OR REPLACE FUNCTION invalidate_group_usage_rollup_state()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    affected_at TIMESTAMPTZ;
    affected_date DATE;
    old_candidate TIMESTAMPTZ;
    new_candidate TIMESTAMPTZ;
    state_expired_before TIMESTAMPTZ;
    configured_timezone TEXT := current_setting('TimeZone');
    current_bucket_start TIMESTAMPTZ :=
        date_trunc('day', clock_timestamp() AT TIME ZONE configured_timezone)
        AT TIME ZONE configured_timezone;
BEGIN
    -- 受影响时刻的选取与 L 223 相同。
    IF TG_OP = 'DELETE' THEN
        old_candidate := OLD.created_at;
    ELSIF OLD.group_id IS NULL THEN
        new_candidate := NEW.created_at;
    ELSIF NEW.group_id IS NULL THEN
        old_candidate := OLD.created_at;
    ELSE
        old_candidate := OLD.created_at;
        new_candidate := NEW.created_at;
    END IF;
    affected_at := LEAST(old_candidate, new_candidate);

    IF affected_at >= current_bucket_start THEN
        -- 当天分支：与 L 223 完全相同，不读 expired_before。
        PERFORM pg_advisory_xact_lock_shared(1398096434, 1196576853);
    ELSE
        -- 借鉴 W 251:89-99：早于 expired_before 的一侧不参与失效。普通 SELECT，不加行锁。
        SELECT expired_before
        INTO state_expired_before
        FROM usage_group_rollup_state
        WHERE id = 1;

        IF state_expired_before IS NOT NULL THEN
            IF old_candidate < state_expired_before THEN
                old_candidate := NULL;
            END IF;
            IF new_candidate < state_expired_before THEN
                new_candidate := NULL;
            END IF;
            affected_at := LEAST(old_candidate, new_candidate);
        END IF;

        IF affected_at IS NULL THEN
            NULL;
        ELSIF affected_at >= current_bucket_start THEN
            -- 偏差：过期一侧被剔除后剩余一侧落在当天时，改走当天的共享屏障，
            -- 保证跨零点发布仍会等待本事务。
            PERFORM pg_advisory_xact_lock_shared(1398096434, 1196576853);
        ELSE
            affected_date := (affected_at AT TIME ZONE configured_timezone)::date;
            UPDATE usage_group_rollup_state
            SET closed_before = LEAST(closed_before, affected_date),
                updated_at = NOW()
            WHERE id = 1
              AND closed_before > affected_date;
        END IF;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$;

CREATE OR REPLACE FUNCTION invalidate_group_usage_rollup_state_after_insert()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    affected_at TIMESTAMPTZ;
    affected_date DATE;
    state_expired_before TIMESTAMPTZ;
    configured_timezone TEXT := current_setting('TimeZone');
    current_bucket_start TIMESTAMPTZ :=
        date_trunc('day', clock_timestamp() AT TIME ZONE configured_timezone)
        AT TIME ZONE configured_timezone;
BEGIN
    SELECT MIN(created_at)
    INTO affected_at
    FROM inserted_usage_logs
    WHERE group_id IS NOT NULL;

    IF affected_at IS NULL THEN
        RETURN NULL;
    END IF;

    IF affected_at >= current_bucket_start THEN
        -- 当天分支：与 L 223 完全相同，不读 expired_before。
        PERFORM pg_advisory_xact_lock_shared(1398096434, 1196576853);
        RETURN NULL;
    END IF;

    -- 借鉴 W 251:143-147：只统计不早于 expired_before 的插入行。普通 SELECT，不加行锁。
    SELECT expired_before
    INTO state_expired_before
    FROM usage_group_rollup_state
    WHERE id = 1;

    IF state_expired_before IS NOT NULL AND affected_at < state_expired_before THEN
        SELECT MIN(created_at)
        INTO affected_at
        FROM inserted_usage_logs
        WHERE group_id IS NOT NULL
          AND created_at >= state_expired_before;

        IF affected_at IS NULL THEN
            RETURN NULL;
        END IF;
        IF affected_at >= current_bucket_start THEN
            -- 偏差：剔除过期行后剩余最早行落在当天时，改走当天的共享屏障。
            PERFORM pg_advisory_xact_lock_shared(1398096434, 1196576853);
            RETURN NULL;
        END IF;
    END IF;

    affected_date := (affected_at AT TIME ZONE configured_timezone)::date;
    UPDATE usage_group_rollup_state
    SET closed_before = LEAST(closed_before, affected_date),
        updated_at = NOW()
    WHERE id = 1
      AND closed_before > affected_date;

    RETURN NULL;
END;
$$;
