package handler

import (
	"github.com/DR-lin-eng/sub2api-no2api/internal/application/service"
	coderws "github.com/coder/websocket"
)

// A queued turn can lose its remaining spending allowance while waiting for a slot.
func acquireOpenAIWSFollowupUserSlot(acquire func() (func(), bool, error), checkWindow func() error) (func(), error) {
	if checkWindow != nil {
		if err := checkWindow(); err != nil {
			return nil, service.NewOpenAIWSClientCloseError(coderws.StatusPolicyViolation, "billing check failed", err)
		}
	}
	userReleaseFunc, userAcquired, err := acquire()
	if err != nil {
		return nil, service.NewOpenAIWSClientCloseError(openAIWSConcurrencyCloseStatus(err), "failed to acquire user concurrency slot", err)
	}
	if !userAcquired {
		return nil, service.NewOpenAIWSClientCloseError(coderws.StatusTryAgainLater, "too many concurrent requests, please retry later", nil)
	}
	if checkWindow != nil {
		if err := checkWindow(); err != nil {
			if userReleaseFunc != nil {
				userReleaseFunc()
			}
			return nil, service.NewOpenAIWSClientCloseError(coderws.StatusPolicyViolation, "billing check failed", err)
		}
	}
	return userReleaseFunc, nil
}
