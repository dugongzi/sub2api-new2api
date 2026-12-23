-- An hour is readable only after its transaction has published the coverage row.
CREATE TABLE IF NOT EXISTS channel_monitor_board_hours (
    hour_start timestamptz PRIMARY KEY,
    refreshed_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS channel_monitor_board_hourly (
    hour_start timestamptz NOT NULL REFERENCES channel_monitor_board_hours(hour_start) ON DELETE CASCADE,
    group_id bigint NOT NULL,
    channel_id bigint,
    model_key text NOT NULL,
    successes bigint NOT NULL,
    failures bigint NOT NULL,
    ttft_sum bigint NOT NULL,
    ttft_count bigint NOT NULL
);

CREATE INDEX IF NOT EXISTS channel_monitor_board_hourly_time_group
    ON channel_monitor_board_hourly (hour_start, group_id);
CREATE INDEX IF NOT EXISTS channel_monitor_board_hourly_group_time
    ON channel_monitor_board_hourly (group_id, hour_start);
CREATE INDEX IF NOT EXISTS channel_monitor_board_hourly_channel_time
    ON channel_monitor_board_hourly (channel_id, hour_start) WHERE channel_id IS NOT NULL;
