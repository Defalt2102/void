package engine

import (
	"context"
	"log/slog"
	"time"

	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/kitecloud/kite/kite-service/pkg/guildevent"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
)

const sleepCheckInterval = 15 * time.Second

// sleepState is what the listeners of an app last heard. The connection is part
// of it, as Discord forgets the status a flow has set when the app connects
// anew. Resuming a connection keeps both.
type sleepState struct {
	connection string
	asleep     bool
}

// sleepWatcher runs the listeners for chatbots that fall asleep or wake up. It
// checks regularly, as a used up limit has no fixed time.
type sleepWatcher struct {
	engine   *Engine
	sessions SessionProvider
	// states are by app ID, only used by run.
	states map[string]sleepState
}

func newSleepWatcher(e *Engine, sessions SessionProvider) *sleepWatcher {
	return &sleepWatcher{engine: e, sessions: sessions, states: make(map[string]sleepState)}
}

func (w *sleepWatcher) run(ctx context.Context) {
	ticker := time.NewTicker(sleepCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.check(ctx)
		}
	}
}

func (w *sleepWatcher) check(ctx context.Context) {
	// Before that, the listeners could be missing.
	if !w.engine.populated.Load() {
		return
	}

	for _, appID := range w.sessions.AppIDs() {
		w.checkApp(ctx, appID)
	}
}

func (w *sleepWatcher) checkApp(ctx context.Context, appID string) {
	last, known := w.states[appID]
	sleeper := w.engine.sleeper(appID)
	// Someone who turns the chatbot off while it sleeps ends that too.
	if sleeper == nil && !last.asleep {
		delete(w.states, appID)
		return
	}

	session, err := w.sessions.AppSession(ctx, appID)
	if err != nil || session == nil {
		return
	}
	// Empty until the app is connected.
	state := sleepState{connection: session.Ready().SessionID}
	if state.connection == "" {
		return
	}

	if sleeper != nil {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		if state.asleep, err = sleeper.Asleep(ctx); err != nil {
			slog.Error(
				"Failed to check if the chatbot is asleep",
				slog.String("app_id", appID),
				slog.String("error", err.Error()),
			)
			return
		}
	}
	if known && state == last {
		return
	}
	w.states[appID] = state

	var event gateway.Event = &guildevent.ChatbotWake{}
	if state.asleep {
		event = &guildevent.ChatbotSleep{}
	}
	w.engine.HandleEvent(appID, session, event)
}

// sleeper is the plugin instance of an app with a character that sleeps, nil if
// it has none.
func (e *Engine) sleeper(appID string) plugin.Sleeper {
	e.RLock()
	app := e.apps[appID]
	e.RUnlock()
	if app == nil {
		return nil
	}

	app.RLock()
	defer app.RUnlock()
	for _, p := range app.pluginInstances {
		if s, ok := p.instance.(plugin.Sleeper); ok {
			return s
		}
	}
	return nil
}
