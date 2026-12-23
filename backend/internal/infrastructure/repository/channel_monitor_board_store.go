package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	"github.com/DR-lin-eng/sub2api-no2api/internal/shared/pgsql"
)

var _ service.BoardSnapshotStore = (*channelMonitorRepository)(nil)

func (r *channelMonitorRepository) BoardBindings(ctx context.Context, ids []int64) (map[int64][]int64, error) {
	result := map[int64][]int64{}
	if len(ids) == 0 {
		return result, nil
	}
	rows, err := r.db.QueryContext(ctx, "SELECT channel_id,group_id FROM channel_groups WHERE channel_id=ANY($1::bigint[]) ORDER BY channel_id,group_id", pgsql.Array(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, g int64
		if err := rows.Scan(&id, &g); err != nil {
			return nil, err
		}
		result[id] = append(result[id], g)
	}
	return result, rows.Err()
}

func boardCardKey(days int, key, revision string) string {
	return fmt.Sprintf("channel-monitor:cards:v2:%d:%s:%s", days, key, revision)
}

func (r *channelMonitorRepository) ReadBoardCards(ctx context.Context, days int, revisions map[string]string) (map[string]service.ChannelMonitorBoardCard, error) {
	// Authorization and directory resolution always precede sharing. The map is
	// immutable after publication, and the service decorates copies of its values.
	raw, err := json.Marshal(revisions)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("%d:%x", days, sha256.Sum256(raw))
	result := r.boardReads.DoChan(key, func() (any, error) {
		read, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return r.readBoardCards(read, days, revisions)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case value := <-result:
		if value.Err != nil {
			return nil, value.Err
		}
		rows, ok := value.Val.(map[string]service.ChannelMonitorBoardCard)
		if !ok {
			return nil, fmt.Errorf("invalid board read result")
		}
		return rows, nil
	}
}

func (r *channelMonitorRepository) readBoardCards(ctx context.Context, days int, revisions map[string]string) (map[string]service.ChannelMonitorBoardCard, error) {
	out := make(map[string]service.ChannelMonitorBoardCard, len(revisions))
	if len(revisions) == 0 {
		return out, nil
	}
	keys := make([]string, 0, len(revisions))
	redisKeys := make([]string, 0, len(revisions))
	for key, rev := range revisions {
		keys = append(keys, key)
		redisKeys = append(redisKeys, boardCardKey(days, key, rev))
	}
	if r.rdb != nil {
		read, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
		values, err := r.rdb.WithTimeout(100*time.Millisecond).MGet(read, redisKeys...).Result()
		cancel()
		if err == nil {
			for i, v := range values {
				raw, ok := v.(string)
				if !ok {
					continue
				}
				var card service.ChannelMonitorBoardCard
				if json.Unmarshal([]byte(raw), &card) == nil && card.GeneratedAt != nil {
					out[keys[i]] = card
				}
			}
		}
	}
	var missing, revs []string
	for _, key := range keys {
		if _, ok := out[key]; !ok {
			missing = append(missing, key)
			revs = append(revs, revisions[key])
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	rows, err := r.db.QueryContext(ctx, `SELECT s.target_key,s.card FROM channel_monitor_board_snapshots s
 JOIN unnest($1::text[],$2::text[]) AS t(target_key,revision) USING(target_key,revision)
 WHERE days=$3 AND generated_at>now()-interval '24 hours'`, pgsql.Array(missing), pgsql.Array(revs), days)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var key string
		var data []byte
		if err := rows.Scan(&key, &data); err != nil {
			return nil, err
		}
		var card service.ChannelMonitorBoardCard
		if json.Unmarshal(data, &card) == nil && card.GeneratedAt != nil {
			out[key] = card
		}
	}
	return out, rows.Err()
}

func (r *channelMonitorRepository) PublishBoardCards(ctx context.Context, days int, revisions map[string]string, cards map[string]service.ChannelMonitorBoardCard) error {
	payload, err := json.Marshal(cards)
	if err != nil {
		return err
	}
	versions := map[string]string{}
	for k := range cards {
		versions[k] = revisions[k]
	}
	revs, err := json.Marshal(versions)
	if err != nil {
		return err
	}
	rows, err := r.db.QueryContext(ctx, `INSERT INTO channel_monitor_board_snapshots AS s (target_key,days,revision,generated_at,card)
 SELECT key,$1,$2::jsonb->>key,(value->>'generated_at')::timestamptz,value FROM jsonb_each($3::jsonb)
 ON CONFLICT(target_key,days) DO UPDATE SET revision=excluded.revision,generated_at=excluded.generated_at,card=excluded.card
 WHERE s.generated_at<=excluded.generated_at RETURNING target_key`, days, string(revs), string(payload))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	var saved []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return err
		}
		saved = append(saved, k)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if r.rdb != nil && len(saved) > 0 {
		write, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
		defer cancel()
		pipe := r.rdb.WithTimeout(150 * time.Millisecond).Pipeline()
		for _, k := range saved {
			raw, err := json.Marshal(cards[k])
			if err == nil {
				pipe.Set(write, boardCardKey(days, k, revisions[k]), raw, 6*time.Minute)
			}
		}
		_, _ = pipe.Exec(write)
	}
	return nil
}
