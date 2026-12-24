package runner

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeRunner struct {
	mu      sync.Mutex
	calls   int
	block   chan struct{}
	release chan struct{}
}

func (f *fakeRunner) Name() string { return "fake" }

func (f *fakeRunner) Available() map[string]bool {
	return map[string]bool{"javascript": true}
}

func (f *fakeRunner) Run(ctx context.Context, req Request) (Result, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	if f.block != nil {
		select {
		case f.block <- struct{}{}:
		default:
		}
		select {
		case <-f.release:
		case <-ctx.Done():
			return Result{}, ctx.Err()
		}
	}
	return Result{Status: "success", Stdout: req.Code, Language: req.Language}, nil
}

func TestDispatcherExecutesJobs(t *testing.T) {
	d := NewDispatcher(&fakeRunner{}, 2, 4, time.Second)
	res, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "ok"})
	if err != nil || res.Stdout != "ok" {
		t.Fatalf("unexpected submit result: %+v err=%v", res, err)
	}
}

func TestDispatcherReturnsBusyWhenQueueFull(t *testing.T) {
	fake := &fakeRunner{block: make(chan struct{}, 1), release: make(chan struct{})}
	d := NewDispatcher(fake, 1, 1, 5*time.Second)

	// First job occupies the single worker.
	firstDone := make(chan error, 1)
	go func() {
		_, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "first"})
		firstDone <- err
	}()
	<-fake.block

	// Second job fills the queue slot.
	secondDone := make(chan error, 1)
	go func() {
		_, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "second"})
		secondDone <- err
	}()
	// Wait until the second job is enqueued (channel length becomes 1).
	deadline := time.Now().Add(time.Second)
	for len(d.jobs) == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}

	// Third job sees a full queue immediately.
	if _, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "third"}); !errors.Is(err, ErrBusy) {
		t.Fatalf("expected ErrBusy, got %v", err)
	}

	close(fake.release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first job failed: %v", err)
	}
	if err := <-secondDone; err != nil {
		t.Fatalf("second job failed: %v", err)
	}
}

func TestDispatcherQueueTimeout(t *testing.T) {
	fake := &fakeRunner{block: make(chan struct{}, 1), release: make(chan struct{})}
	d := NewDispatcher(fake, 1, 4, 80*time.Millisecond)

	firstDone := make(chan error, 1)
	go func() {
		_, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "first"})
		firstDone <- err
	}()
	<-fake.block

	if _, err := d.Submit(context.Background(), Request{Language: "javascript", Code: "queued"}); !errors.Is(err, ErrQueueTimeout) {
		t.Fatalf("expected ErrQueueTimeout, got %v", err)
	}

	close(fake.release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first job failed: %v", err)
	}
}

func TestDispatcherRespectsContextCancel(t *testing.T) {
	fake := &fakeRunner{block: make(chan struct{}, 1), release: make(chan struct{})}
	d := NewDispatcher(fake, 1, 4, 5*time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := d.Submit(ctx, Request{Language: "javascript", Code: "running"})
		done <- err
	}()
	<-fake.block
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatalf("Submit did not return after context cancel")
	}
	close(fake.release)
}
