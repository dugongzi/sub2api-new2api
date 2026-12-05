-- Keep keyset-paginated channel-monitor board target scans bounded by enabled
-- active/passive monitor rows. The active target is currently stored as
-- repository-private metadata in extra_headers.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_channel_monitors_board_active_group
    ON channel_monitors (
        provider,
        (CASE
            WHEN extra_headers->>'sub2api:managed_api_key_group_id' ~ '^[1-9][0-9]*$'
            THEN (extra_headers->>'sub2api:managed_api_key_group_id')::bigint
         END),
        id
    )
    WHERE enabled = TRUE AND monitor_mode = 'active';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_channel_monitors_board_passive_channel
    ON channel_monitors (provider, channel_id, id)
    WHERE enabled = TRUE AND monitor_mode = 'passive' AND channel_id IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_channel_monitors_board_passive_group
    ON channel_monitors (provider, group_id, id)
    WHERE enabled = TRUE AND monitor_mode = 'passive' AND group_id IS NOT NULL;
