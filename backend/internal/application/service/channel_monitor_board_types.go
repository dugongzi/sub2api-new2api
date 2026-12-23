package service

import (
	"context"
	"strconv"
	"time"
)

const (
	ChannelMonitorBoardTargetChannel             = "channel"
	ChannelMonitorBoardTargetGroup               = "group"
	DefaultChannelMonitorTimelinePoints          = 20
	ChannelMonitorBoardRecentWindowSeconds       = 15 * 60
	ChannelMonitorBoardRecentMinSamples    int64 = 10
	channelMonitorBoardBatchSize                 = 20
	// The first page is small so the first cards paint quickly; pages then double up to the batch size.
	channelMonitorBoardFirstBatchSize = 2
)

// ChannelMonitorBoardTarget identifies the exact target represented by one
// status-board card. A channel target and one of its group targets are distinct.
type ChannelMonitorBoardTarget struct {
	Provider   string
	TargetType string
	TargetID   int64
	Name       string
	RateMin    *float64
	RateMax    *float64
}

func (t ChannelMonitorBoardTarget) Key() string {
	return t.Provider + ":" + t.TargetType + ":" + strconv.FormatInt(t.TargetID, 10)
}

type ChannelMonitorBoardCursor struct {
	Provider   string
	TargetType string
	TargetID   int64
}

// ChannelMonitorBoardMonitor is deliberately credential-free. Repository
// implementations must never select or return endpoint/API-key fields here.
type ChannelMonitorBoardMonitor struct {
	ID                int64
	Name              string
	Provider          string
	MonitorMode       string
	PrimaryModel      string
	ExtraModels       []string
	GroupName         string
	AllModels         bool
	AllModelsSnapshot []string
}

type ChannelMonitorBoardProbeRef struct {
	MonitorID    int64
	PrimaryModel string
}

type ChannelMonitorBoardPassiveModels struct {
	Target ChannelMonitorBoardTarget
	Models []string
}

type ChannelMonitorBoardActiveSample struct {
	MonitorID int64
	Bucket    int
	Status    string
	LatencyMs *int
	CheckedAt time.Time
}

type ChannelMonitorBoardPassiveSample struct {
	Target       ChannelMonitorBoardTarget
	Bucket       int
	IsRecent     bool
	SuccessCount int64
	FailureCount int64
	AvgTTFTMs    *int
	TTFTSumMs    int64
	TTFTCount    int64
}

type ChannelMonitorBoardActiveBucket struct {
	Status    string     `json:"status"`
	LatencyMs *int       `json:"latency_ms"`
	CheckedAt *time.Time `json:"checked_at"`
}

type ChannelMonitorBoardPassiveBucket struct {
	Status       string    `json:"status"`
	SuccessCount int64     `json:"success_count"`
	FailureCount int64     `json:"failure_count"`
	AvgTTFTMs    *int      `json:"avg_ttft_ms"`
	BucketStart  time.Time `json:"bucket_start"`
}

type ChannelMonitorBoardProbe struct {
	MonitorID int64                             `json:"monitor_id"`
	Name      string                            `json:"name"`
	Model     string                            `json:"model"`
	Timeline  []ChannelMonitorBoardActiveBucket `json:"timeline"`
}

type ChannelMonitorBoardPassive struct {
	Configured   bool                               `json:"configured"`
	MonitorIDs   []int64                            `json:"monitor_ids"`
	SuccessCount int64                              `json:"success_count"`
	FailureCount int64                              `json:"failure_count"`
	SuccessRate  *float64                           `json:"success_rate"`
	Status       string                             `json:"status"`
	AvgTTFTMs    *int                               `json:"avg_ttft_ms"`
	RecentHealth ChannelMonitorBoardRecentHealth    `json:"recent_health"`
	Timeline     []ChannelMonitorBoardPassiveBucket `json:"timeline"`
}

// ChannelMonitorBoardRecentHealth summarizes request samples from the fixed
// recent-health window, independent of the selected historical timeline range.
type ChannelMonitorBoardRecentHealth struct {
	WindowSeconds int      `json:"window_seconds"`
	MinSamples    int64    `json:"min_samples"`
	Status        string   `json:"status"`
	SampleCount   int64    `json:"sample_count"`
	SuccessCount  int64    `json:"success_count"`
	FailureCount  int64    `json:"failure_count"`
	SuccessRate   *float64 `json:"success_rate"`
	AvgTTFTMs     *int     `json:"avg_ttft_ms"`
}

type ChannelMonitorBoardCard struct {
	GeneratedAt      *time.Time                 `json:"generated_at,omitempty"`
	State            string                     `json:"state,omitempty"`
	Key              string                     `json:"key"`
	Provider         string                     `json:"provider"`
	TargetType       string                     `json:"target_type"`
	Name             string                     `json:"name"`
	RateMin          *float64                   `json:"rate_min"`
	RateMax          *float64                   `json:"rate_max"`
	ActiveConfigured bool                       `json:"active_configured"`
	Active           []ChannelMonitorBoardProbe `json:"active"`
	Passive          ChannelMonitorBoardPassive `json:"passive"`
}

type ChannelMonitorBoardMeta struct {
	Days           int       `json:"days"`
	StartAt        time.Time `json:"start_at"`
	EndAt          time.Time `json:"end_at"`
	TimelinePoints int       `json:"timeline_points"`
}

type ChannelMonitorBoardDone struct {
	TargetCount int    `json:"target_count"`
	Status      string `json:"status"`
}

// ChannelMonitorBoardFrame is an application-level event. The transport layer
// decides how to encode it (currently Server-Sent Events).
type ChannelMonitorBoardFrame struct {
	Event string
	Data  any
}

// ChannelMonitorBoardRepository is kept as a narrow optional port so existing
// monitor CRUD/scheduler test repositories do not need to implement board-only
// queries.
type ChannelMonitorBoardRepository interface {
	ListStatusBoardTargets(ctx context.Context, after *ChannelMonitorBoardCursor, limit int) ([]*ChannelMonitorBoardTarget, error)
	ListStatusBoardMonitors(ctx context.Context, targets []*ChannelMonitorBoardTarget) (map[string][]*ChannelMonitorBoardMonitor, error)
	ListStatusBoardActiveSamples(ctx context.Context, probes []ChannelMonitorBoardProbeRef, start, end time.Time, buckets int) ([]*ChannelMonitorBoardActiveSample, error)
	AggregateStatusBoardPassive(ctx context.Context, targets []ChannelMonitorBoardPassiveModels, start, end time.Time, buckets int) ([]*ChannelMonitorBoardPassiveSample, error)
}
