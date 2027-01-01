package clicore

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/forgen-team/punisher/internal/llm"
)

// fakeGateway turns a call away when more than max run at once, as claude-gateway does.
type fakeGateway struct {
	max, active, peak, turned atomic.Int32
	refuse                    atomic.Int32 // turn away this many calls first
	err                       error
}

func (f *fakeGateway) Create(_ context.Context, _ string, _ llm.MessagesRequest) (llm.MessagesResult, error) {
	n := f.active.Add(1)
	defer f.active.Add(-1)
	if f.refuse.Add(-1) >= 0 || n > f.max.Load() {
		f.turned.Add(1)
		return llm.MessagesResult{}, f.err
	}
	if n > f.peak.Load() {
		f.peak.Store(n)
	}
	time.Sleep(10 * time.Millisecond)
	return llm.MessagesResult{Text: "ok"}, nil
}

func (f *fakeGateway) Stream(ctx context.Context, k string, r llm.MessagesRequest, _ func(string) error) (llm.MessagesResult, error) {
	return f.Create(ctx, k, r)
}

func queueTimeout() error {
	return &llm.LLMError{Code: "claude_timeout", Message: "claude-gateway: claude_timeout: timed out waiting in interactive queue", Err: llm.ErrTimeout}
}

func newQueued(f *fakeGateway) *Queued {
	return &Queued{Client: f, Gate: NewGate(GateConfig{LongQueueWait: 2 * time.Second}), Codes: CodesFor("claude-gateway", ""), RetryPause: time.Millisecond}
}

func TestQueuedLongCallsTakeTurnsBeforeTheGateway(t *testing.T) {
	f := &fakeGateway{err: queueTimeout()}
	f.max.Store(2)
	q := newQueued(f)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := q.Create(context.Background(), "", llm.MessagesRequest{Timeout: 5 * time.Minute}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if f.turned.Load() != 0 || f.peak.Load() != 2 {
		t.Errorf("turned away %d, peak %d", f.turned.Load(), f.peak.Load())
	}
}

func TestQueuedAsksAgainOnlyWhenTheCallNeverStarted(t *testing.T) {
	long, short := llm.MessagesRequest{Timeout: 5 * time.Minute}, llm.MessagesRequest{Timeout: 30 * time.Second}
	callTimeout := &llm.LLMError{Code: "claude_timeout", Message: "claude-gateway: claude_timeout: claude call exceeded timeout", Err: llm.ErrTimeout}
	for name, c := range map[string]struct {
		req    llm.MessagesRequest
		err    error
		turned int32
		ok     bool
	}{
		"long, busy gateway":  {long, queueTimeout(), 3, true},
		"long, call timeout":  {long, callTimeout, 1, false},
		"brief, busy gateway": {short, queueTimeout(), 1, false},
	} {
		f := &fakeGateway{err: c.err}
		f.max.Store(2)
		f.refuse.Store(3)
		_, err := newQueued(f).Create(context.Background(), "", c.req)
		if (err == nil) != c.ok || f.turned.Load() != c.turned {
			t.Errorf("%s: err %v, turned away %d", name, err, f.turned.Load())
		}
	}
}
