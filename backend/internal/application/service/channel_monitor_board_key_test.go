package service

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestChannelMonitorBoardCardKeyIsStableOpaqueAndSecretBound(t *testing.T) {
	secret := "deployment-secret-for-board-tests"
	target := ChannelMonitorBoardTarget{
		Provider:   "openai",
		TargetType: ChannelMonitorBoardTargetGroup,
		TargetID:   42,
	}

	key := channelMonitorBoardCardKey(secret, target, 1)
	if key != "board--FnSoAfkkKR1DHnQfzN39dk4ax-ITWDoDd2Q3WokYxY" {
		t.Fatalf("card key = %q, want stable HMAC key", key)
	}
	if got := channelMonitorBoardCardKey(secret, target, 99); got != key {
		t.Fatalf("same target and secret produced different keys: %q != %q", got, key)
	}
	if !strings.HasPrefix(key, "board-") {
		t.Fatalf("card key %q lacks board- prefix", key)
	}
	encodedDigest := strings.TrimPrefix(key, "board-")
	digest, err := base64.RawURLEncoding.DecodeString(encodedDigest)
	if err != nil || len(digest) != 32 {
		t.Fatalf("card key digest is not an opaque SHA-256 HMAC: len=%d err=%v", len(digest), err)
	}
	if strings.Contains(key, target.Provider) || strings.Contains(key, target.TargetType) || strings.Contains(key, "42") {
		t.Fatalf("card key exposes target tuple fields: %q", key)
	}

	otherSecret := channelMonitorBoardCardKey("different-deployment-secret", target, 1)
	if otherSecret == key {
		t.Fatal("different deployment secret produced the same key")
	}
	for name, otherTarget := range map[string]ChannelMonitorBoardTarget{
		"provider":    {Provider: "anthropic", TargetType: target.TargetType, TargetID: target.TargetID},
		"target type": {Provider: target.Provider, TargetType: ChannelMonitorBoardTargetChannel, TargetID: target.TargetID},
		"target id":   {Provider: target.Provider, TargetType: target.TargetType, TargetID: target.TargetID + 1},
	} {
		t.Run(name, func(t *testing.T) {
			if got := channelMonitorBoardCardKey(secret, otherTarget, 1); got == key {
				t.Fatalf("distinct target produced the same card key %q", got)
			}
		})
	}
}

func TestChannelMonitorBoardCardKeyWithoutDeploymentSecretUsesLegacyOpaqueOrdinal(t *testing.T) {
	target := ChannelMonitorBoardTarget{Provider: "openai", TargetType: ChannelMonitorBoardTargetGroup, TargetID: 42}
	key := channelMonitorBoardCardKey("", target, 7)
	if key != "card-7" {
		t.Fatalf("empty-secret fallback key = %q, want same-window legacy key card-7", key)
	}
	if strings.Contains(key, target.Key()) || strings.Contains(key, "42") {
		t.Fatalf("empty-secret fallback exposed target identity: %q", key)
	}
	if strings.HasPrefix(key, "board-") {
		t.Fatalf("empty-secret fallback must not claim cross-request stability: %q", key)
	}
}
