package engine

import (
	"context"
	"sync"
)

// runningFlows counts the flows that run, so a shutdown can wait for them.
type runningFlows struct {
	mu       sync.Mutex
	count    int
	stopping bool
	// idle is closed once no flow runs after stop.
	idle chan struct{}
}

func newRunningFlows() *runningFlows {
	return &runningFlows{idle: make(chan struct{})}
}

// start reports whether a flow can start, which it can't during a shutdown.
// Each start that's true needs a done.
func (r *runningFlows) start() bool {
	if r == nil {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopping {
		return false
	}
	r.count++
	return true
}

func (r *runningFlows) done() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.count--
	if r.stopping && r.count == 0 {
		close(r.idle)
	}
}

func (r *runningFlows) isStopping() bool {
	if r == nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.stopping
}

// stop keeps new flows from starting and waits for the running ones until ctx
// is done. It returns how many still run.
func (r *runningFlows) stop(ctx context.Context) int {
	r.mu.Lock()
	if !r.stopping {
		r.stopping = true
		if r.count == 0 {
			close(r.idle)
		}
	}
	r.mu.Unlock()

	select {
	case <-r.idle:
	case <-ctx.Done():
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	return r.count
}
