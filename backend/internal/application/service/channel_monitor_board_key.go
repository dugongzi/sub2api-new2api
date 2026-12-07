package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strconv"
)

const channelMonitorBoardCardKeyDomain = "sub2api/channel-monitor-board/v1\x00"

func channelMonitorBoardCardKey(deploymentSecret string, target ChannelMonitorBoardTarget, legacyOrdinal int) string {
	if deploymentSecret == "" {
		return "card-" + strconv.Itoa(legacyOrdinal)
	}
	mac := hmac.New(sha256.New, []byte(deploymentSecret))
	_, _ = mac.Write([]byte(channelMonitorBoardCardKeyDomain + target.Key()))
	return "board-" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
