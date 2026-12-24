package runner

import (
	"context"
	"sync"
	"time"
)

// Dispatcher bounds how many snippets run concurrently and how many requests
// may wait in the queue, so bursts of run requests never block the API.
type Dispatcher struct {
	runner       Runner
	jobs         chan *runJob
	queueTimeout time.Duration
}

type runJob struct {
	ctx     context.Context
	req     Request
	started chan struct{}
	done    chan jobOutcome
	once    sync.Once
}

type jobOutcome struct {
	result Result
	err    error
}

// NewDispatcher starts worker goroutines and returns a Dispatcher.
func NewDispatcher(r Runner, workers, queueSize int, queueTimeout time.Duration) *Dispatcher {
	if workers <= 0 {
		workers = 1
	}
	if queueSize <= 0 {
		queueSize = 1
	}
	if queueTimeout <= 0 {
		queueTimeout = 10 * time.Second
	}
	d := &Dispatcher{
		runner:       r,
		jobs:         make(chan *runJob, queueSize),
		queueTimeout: queueTimeout,
	}
	for i := 0; i < workers; i++ {
		go d.worker()
	}
	return d
}

func (d *Dispatcher) worker() {
	for job := range d.jobs {
		job.once.Do(func() { close(job.started) })
		if job.ctx.Err() != nil {
			job.done <- jobOutcome{err: job.ctx.Err()}
			continue
		}
		res, err := d.runner.Run(job.ctx, job.req)
		job.done <- jobOutcome{result: res, err: err}
	}
}

// Submit queues a run request. It returns ErrBusy when the queue is full and
// ErrQueueTimeout when the job could not start before the queue timeout. The
// context cancellation aborts waiting and running.
func (d *Dispatcher) Submit(ctx context.Context, req Request) (Result, error) {
	jobCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	job := &runJob{
		ctx:     jobCtx,
		req:     req,
		started: make(chan struct{}),
		done:    make(chan jobOutcome, 1),
	}
	select {
	case d.jobs <- job:
	default:
		return Result{}, ErrBusy
	}

	queueTimer := time.NewTimer(d.queueTimeout)
	defer queueTimer.Stop()

	select {
	case <-job.started:
		select {
		case out := <-job.done:
			return out.result, out.err
		case <-ctx.Done():
			cancel()
			return Result{}, ctx.Err()
		}
	case out := <-job.done:
		return out.result, out.err
	case <-queueTimer.C:
		cancel()
		return Result{}, ErrQueueTimeout
	case <-ctx.Done():
		cancel()
		return Result{}, ctx.Err()
	}
}

// Runner returns the underlying Runner implementation.
func (d *Dispatcher) Runner() Runner { return d.runner }
