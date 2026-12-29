package engine

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/schedule"
	"github.com/stretchr/testify/assert"
	"gopkg.in/guregu/null.v4"
)

func TestShutdownWaitsForRunningFlows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := NewEngine(Env{})
		assert.True(t, e.env.running.start())
		go func() {
			time.Sleep(3 * time.Second)
			e.env.running.done()
		}()

		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		start := time.Now()
		e.Shutdown(ctx)

		assert.Equal(t, 3*time.Second, time.Since(start))
		assert.False(t, e.env.running.start(), "no flow starts during a shutdown")
	})
}

func TestShutdownGivesUpOnSlowFlows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := NewEngine(Env{})
		assert.True(t, e.env.running.start())

		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		start := time.Now()
		e.Shutdown(ctx)
		assert.Equal(t, 15*time.Second, time.Since(start))

		// Finishing late must not panic.
		e.env.running.done()
	})
}

// A run right before a shutdown is persisted, or the restart would repeat it.
func TestShutdownPersistsLastRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		listeners := &fakeScheduleListenerStore{
			lastRuns:  make(map[string]time.Time),
			listeners: []*model.EventListener{scheduledListener("* * * * *")},
		}
		logs := &fakeLogStore{entries: make(chan model.LogEntry, 1)}
		e := newScheduleTestEngine(listeners, logs)
		e.env.FeatureProvider = fakeFeatures{minIntervalSeconds: 60}
		e.env.ResumePointStore = &fakeNoTimersStore{}
		e.populate(context.Background())

		ctx, cancel := context.WithCancel(context.Background())
		e.RunScheduler(ctx, fakeSessions{})
		// Before the next flush.
		<-logs.entries
		cancel()
		e.Shutdown(context.Background())

		assert.Contains(t, listeners.lastRuns, "listener")
	})
}

type fakeNoTimersStore struct{ store.ResumePointStore }

func (*fakeNoTimersStore) HasDueTimerResumePoints(ctx context.Context, now time.Time) (bool, error) {
	return false, nil
}

// A timer that's due during a shutdown isn't deleted, so it resumes after the
// restart.
func TestShutdownKeepsTimers(t *testing.T) {
	e := NewEngine(Env{})
	e.Shutdown(context.Background())
	assert.False(t, e.env.running.start())

	// DeleteTimerResumePoint of the nil store would panic.
	listener, err := NewEventListener(scheduledListener("* * * * *"), e.env, false)
	assert.NoError(t, err)
	a := NewApp("app", e.env)
	a.AddEventListener("listener", listener)
	state := flow.NewFlowContextState()
	state.ResumeTrigger = &flow.FlowTrigger{Event: &schedule.Event{}}
	_, ok := a.claimTimer(&model.ResumePoint{
		ID:              "timer",
		EventListenerID: null.StringFrom("listener"),
		FlowNodeID:      "log",
		FlowState:       *state,
	}, nil, nil)
	assert.False(t, ok)
}
