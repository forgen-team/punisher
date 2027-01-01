package clicore

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/forgen-team/punisher/internal/llm"
)

// Queued puts a Gate in front of a client whose other side has a short queue
// of its own, shared with other apps (the Witems claude-gateway: 45 s). Calls
// take turns here; a long generation the other side turned away before it
// started is asked again until LongQueueWait is over.
type Queued struct {
	Client llm.Client
	Gate   *Gate
	Codes  Codes
	// RetryPause is the time between two asks (default 5s).
	RetryPause time.Duration
}

// Create implements llm.Client.
func (q *Queued) Create(ctx context.Context, apiKey string, req llm.MessagesRequest) (llm.MessagesResult, error) {
	return q.call(ctx, req, func() (llm.MessagesResult, error) { return q.Client.Create(ctx, apiKey, req) })
}

// Stream implements llm.Client.
func (q *Queued) Stream(ctx context.Context, apiKey string, req llm.MessagesRequest, onDelta func(string) error) (llm.MessagesResult, error) {
	return q.call(ctx, req, func() (llm.MessagesResult, error) { return q.Client.Stream(ctx, apiKey, req, onDelta) })
}

// call runs ask with the caller's ctx, not the gate's: the client bounds the call itself.
func (q *Queued) call(ctx context.Context, req llm.MessagesRequest, ask func() (llm.MessagesResult, error)) (llm.MessagesResult, error) {
	giveUp := time.Now().Add(q.Gate.cfg.LongQueueWait)
	_, done, aerr := q.Gate.Admit(ctx, req, q.Codes)
	if aerr != nil {
		return llm.MessagesResult{}, q.Codes.ToLLMError(aerr)
	}
	defer done()
	long := LaneOf(ctx, req) == LaneInteractive && q.Gate.Timeout(req) >= LongCall
	pause := q.RetryPause
	if pause <= 0 {
		pause = 5 * time.Second
	}
	for {
		res, err := ask()
		if err == nil || !long || !turnedAway(err) || time.Now().Add(pause).After(giveUp) {
			return res, err
		}
		select {
		case <-ctx.Done():
			return llm.MessagesResult{}, err
		case <-time.After(pause):
		}
	}
}

// turnedAway: the call never started, so asking again costs nothing. The
// gateway reports a queue timeout with the code of a call timeout; only its
// message ("timed out waiting in … queue") tells them apart.
func turnedAway(err error) bool {
	var le *llm.LLMError
	return errors.As(err, &le) && (le.Code == CodeQueueFull || strings.Contains(le.Message, "timed out waiting in"))
}
