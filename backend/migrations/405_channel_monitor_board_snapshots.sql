CREATE TABLE IF NOT EXISTS channel_monitor_board_snapshots (
    target_key text NOT NULL,
    days smallint NOT NULL CHECK (days IN (7,15,30)),
    revision text NOT NULL,
    generated_at timestamptz NOT NULL,
    card jsonb NOT NULL,
    PRIMARY KEY (target_key, days)
);
CREATE INDEX IF NOT EXISTS channel_monitor_board_snapshots_age ON channel_monitor_board_snapshots(generated_at);
