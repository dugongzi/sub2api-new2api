package openai_ws_v2

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	coderws "github.com/coder/websocket"
	"github.com/stretchr/testify/require"
)

func TestRelay_OnTurnComplete_FirstTokenMsRecordedForEveryTurn(t *testing.T) {
	t.Parallel()
	for _, client := range []struct {
		name  string
		delay time.Duration
	}{{"immediate", 0}, {"delayed", time.Minute}} {
		t.Run(client.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				testRelayTurnTiming(t, client.delay)
			})
		})
	}
}

func testRelayTurnTiming(t *testing.T, clientDelay time.Duration) {
	t.Helper()

	clientConn := newPassthroughTestFrameConn(nil, false)
	upstreamConn := newPassthroughTestFrameConn(nil, false)
	firstTurnAt := time.Now()
	var secondTurnAt time.Time

	turns := make(chan RelayTurnResult, 2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = Relay(
			ctx,
			clientConn,
			upstreamConn,
			[]byte(`{"type":"response.create","model":"gpt-5.3-codex","input":[]}`),
			RelayOptions{
				FirstTurnStartedAt: firstTurnAt,
				TakeNextTurnStartedAt: func() time.Time {
					return secondTurnAt
				},
				OnTurnComplete: func(current RelayTurnResult) {
					turns <- current
				},
			},
		)
	}()

	// sendTurn replays one real OpenAI turn: only response.created and the
	// terminal event carry response.id, the deltas in between do not.
	sendUpstream := func(at time.Time, payload string) {
		forwarded := len(clientConn.Writes())
		time.Sleep(time.Until(at))
		upstreamConn.readCh <- passthroughTestFrame{msgType: coderws.MessageText, payload: []byte(payload)}
		// Wait until the frame is observed and forwarded before moving the clock.
		synctest.Wait()
		require.Len(t, clientConn.Writes(), forwarded+1)
	}
	sendTurn := func(responseID string, startAt time.Time) RelayTurnResult {
		sendUpstream(startAt.Add(100*time.Millisecond), `{"type":"response.created","response":{"id":"`+responseID+`"}}`)
		sendUpstream(startAt.Add(700*time.Millisecond), `{"type":"response.output_text.delta","delta":"Hi"}`)
		sendUpstream(startAt.Add(900*time.Millisecond), `{"type":"response.output_text.delta","delta":" there"}`)
		sendUpstream(startAt.Add(2*time.Second), `{"type":"response.completed","response":{"id":"`+responseID+`","usage":{"input_tokens":1,"output_tokens":2}}}`)
		select {
		case turn := <-turns:
			return turn
		case <-time.After(time.Second):
			t.Fatalf("turn %s did not complete", responseID)
			return RelayTurnResult{}
		}
	}

	synctest.Wait()
	require.Len(t, upstreamConn.Writes(), 1)
	require.JSONEq(t, `{"type":"response.create","model":"gpt-5.3-codex","input":[]}`, string(upstreamConn.Writes()[0].payload))
	firstTurn := sendTurn("resp_first", firstTurnAt)

	time.Sleep(clientDelay)
	secondTurnAt = time.Now()
	clientConn.readCh <- passthroughTestFrame{
		msgType: coderws.MessageText,
		payload: []byte(`{"type":"response.create","model":"gpt-5.3-codex","input":[]}`),
	}
	synctest.Wait()
	require.Len(t, upstreamConn.Writes(), 2)
	require.JSONEq(t, `{"type":"response.create","model":"gpt-5.3-codex","input":[]}`, string(upstreamConn.Writes()[1].payload))
	secondTurn := sendTurn("resp_second", secondTurnAt)

	// StartedAt is the accepted response.create instant (the handshake time for
	// the first turn), not the later response.created event.
	require.Equal(t, firstTurnAt, firstTurn.StartedAt)
	require.Equal(t, secondTurnAt, secondTurn.StartedAt)
	for _, turn := range []RelayTurnResult{firstTurn, secondTurn} {
		require.NotNil(t, turn.FirstTokenMs, "turn %s must record its own first token", turn.RequestID)
		require.Equal(t, 700, *turn.FirstTokenMs, "turn %s first token is measured from its own start", turn.RequestID)
		require.Equal(t, 2*time.Second, turn.Duration)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("relay did not stop after cancellation")
	}
}
