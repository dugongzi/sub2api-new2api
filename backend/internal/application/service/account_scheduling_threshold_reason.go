package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// 账号用量阈值停调的结构化原因载荷（写入 temp_unschedulable_reason）。
//
// 与其它临时停调（错误码规则、401、余额不足）共用同一列，因此用 source 字段区分，
// 避免周期性阈值评估把别的子系统写入的停调误判为“自己写的”而清除或续期。

// AccountSchedulingThresholdReasonSource 是阈值停调原因载荷的 source 标识。
const AccountSchedulingThresholdReasonSource = "account_scheduling_threshold"

const (
	defaultTempUnschedReasonErrorMessage          = "temporary scheduling block reason unavailable"
	defaultAccountSchedulingThresholdErrorMessage = "account scheduling threshold reached"
)

type tempUnschedReasonPayload struct {
	Source           string  `json:"source,omitempty"`
	Platform         string  `json:"platform,omitempty"`
	Window           string  `json:"window,omitempty"`
	Scope            string  `json:"scope,omitempty"`
	ThresholdPercent int     `json:"threshold_percent,omitempty"`
	UsedPercent      float64 `json:"used_percent,omitempty"`
	UntilUnix        int64   `json:"until_unix,omitempty"`
	TriggeredAtUnix  int64   `json:"triggered_at_unix,omitempty"`
	ErrorMessage     string  `json:"error_message"`
}

// AccountSchedulingThresholdReasonInput 是构造详细停调原因所需的决策字段。
type AccountSchedulingThresholdReasonInput struct {
	Platform         string
	Window           string
	Scope            string
	ThresholdPercent int
	UsedPercent      float64
	Until            time.Time
	Now              time.Time
}

// BuildTempUnschedReasonPayload 构造只带 source 与错误文案的通用载荷。
func BuildTempUnschedReasonPayload(source string, errorMessage string) string {
	payload := tempUnschedReasonPayload{
		Source:       strings.TrimSpace(source),
		ErrorMessage: normalizeTempUnschedReasonErrorMessage(errorMessage, defaultTempUnschedReasonErrorMessage),
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return payload.ErrorMessage
	}
	return string(raw)
}

// BuildAccountSchedulingThresholdReason 构造只带 source 与错误文案的阈值停调原因。
func BuildAccountSchedulingThresholdReason(errorMessage string) string {
	return BuildTempUnschedReasonPayload(
		AccountSchedulingThresholdReasonSource,
		normalizeTempUnschedReasonErrorMessage(errorMessage, defaultAccountSchedulingThresholdErrorMessage),
	)
}

// BuildDetailedAccountSchedulingThresholdReason 构造带平台、窗口、阈值与重置时间的详细原因。
func BuildDetailedAccountSchedulingThresholdReason(input AccountSchedulingThresholdReasonInput) string {
	triggeredAt := input.Now
	if triggeredAt.IsZero() {
		triggeredAt = time.Now().UTC()
	}
	payload := tempUnschedReasonPayload{
		Source:           AccountSchedulingThresholdReasonSource,
		Platform:         strings.TrimSpace(input.Platform),
		Window:           strings.TrimSpace(input.Window),
		Scope:            strings.TrimSpace(input.Scope),
		ThresholdPercent: input.ThresholdPercent,
		UsedPercent:      input.UsedPercent,
		TriggeredAtUnix:  triggeredAt.Unix(),
		ErrorMessage:     buildAccountSchedulingThresholdErrorMessage(input),
	}
	if !input.Until.IsZero() {
		payload.UntilUnix = input.Until.UTC().Unix()
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return payload.ErrorMessage
	}
	return string(raw)
}

// IsAccountSchedulingThresholdReason 报告 rawReason 是否为阈值评估器写入的停调原因。
func IsAccountSchedulingThresholdReason(rawReason string) bool {
	payload, ok := parseTempUnschedReasonPayload(rawReason)
	if !ok {
		return false
	}
	return payload.Source == AccountSchedulingThresholdReasonSource
}

func parseTempUnschedReasonPayload(rawReason string) (tempUnschedReasonPayload, bool) {
	rawReason = strings.TrimSpace(rawReason)
	if rawReason == "" {
		return tempUnschedReasonPayload{}, false
	}

	var payload tempUnschedReasonPayload
	if err := json.Unmarshal([]byte(rawReason), &payload); err != nil {
		return tempUnschedReasonPayload{}, false
	}
	payload.Source = strings.TrimSpace(payload.Source)
	payload.ErrorMessage = strings.TrimSpace(payload.ErrorMessage)
	return payload, true
}

func normalizeTempUnschedReasonErrorMessage(errorMessage string, fallback string) string {
	errorMessage = strings.TrimSpace(errorMessage)
	if errorMessage != "" {
		return errorMessage
	}

	fallback = strings.TrimSpace(fallback)
	if fallback != "" {
		return fallback
	}
	return defaultTempUnschedReasonErrorMessage
}

func buildAccountSchedulingThresholdErrorMessage(input AccountSchedulingThresholdReasonInput) string {
	platform := strings.TrimSpace(input.Platform)
	if platform == "" {
		platform = "account"
	}

	target := strings.TrimSpace(input.Window)
	if scope := strings.TrimSpace(input.Scope); scope != "" {
		if target == "" {
			target = scope
		} else {
			target = target + "/" + scope
		}
	}
	if target == "" {
		target = "usage window"
	}

	threshold := input.ThresholdPercent
	if threshold <= 0 {
		threshold = 100
	}

	untilText := "the window reset"
	if !input.Until.IsZero() {
		untilText = input.Until.UTC().Format(time.RFC3339)
	}

	return fmt.Sprintf(
		"%s scheduling threshold reached for %s: %.1f%% used >= %d%%; paused until %s",
		platform,
		target,
		input.UsedPercent,
		threshold,
		untilText,
	)
}

// tempUnschedStateFromStoredReason 把已存的停调原因还原为 TempUnschedState，供运行时缓存回填。
func tempUnschedStateFromStoredReason(rawReason string, fallbackUntilUnix int64) *TempUnschedState {
	state := &TempUnschedState{
		UntilUnix: fallbackUntilUnix,
		RuleIndex: -1,
	}

	rawReason = strings.TrimSpace(rawReason)
	if rawReason == "" {
		state.ErrorMessage = defaultTempUnschedReasonErrorMessage
		return state
	}

	parsed := TempUnschedState{RuleIndex: -1}
	if err := json.Unmarshal([]byte(rawReason), &parsed); err == nil {
		if fallbackUntilUnix > parsed.UntilUnix {
			parsed.UntilUnix = fallbackUntilUnix
		}
		if strings.TrimSpace(parsed.ErrorMessage) == "" {
			if IsAccountSchedulingThresholdReason(rawReason) {
				parsed.ErrorMessage = defaultAccountSchedulingThresholdErrorMessage
			} else {
				parsed.ErrorMessage = rawReason
			}
		}
		return &parsed
	}

	state.ErrorMessage = rawReason
	return state
}
