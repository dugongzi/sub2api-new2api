package handler

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenAIWSFollowupUserSlotKeyWindow(t *testing.T) {
	for _, tc := range []struct {
		name                                  string
		denyAt, calls, acquisitions, releases int
	}{
		{"standard", -1, 0, 1, 0},
		{"allowed", 0, 2, 1, 0},
		{"exhausted before wait", 1, 1, 0, 0},
		{"exhausted in queue", 2, 2, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls, acquisitions, releases int
			denied := errors.New("window exhausted")
			var check func() error
			if tc.denyAt >= 0 {
				check = func() error {
					calls++
					if calls == tc.denyAt {
						return denied
					}
					return nil
				}
			}
			release, err := acquireOpenAIWSFollowupUserSlot(func() (func(), bool, error) {
				acquisitions++
				return func() { releases++ }, true, nil
			}, check)
			require.Equal(t, tc.calls, calls)
			require.Equal(t, tc.acquisitions, acquisitions)
			require.Equal(t, tc.releases, releases)
			if tc.denyAt > 0 {
				require.ErrorIs(t, err, denied)
				require.Nil(t, release)
				return
			}
			require.NoError(t, err)
			release()
			require.Equal(t, 1, releases)
		})
	}
}
