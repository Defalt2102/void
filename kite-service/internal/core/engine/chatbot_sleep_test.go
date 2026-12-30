package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/diamondburned/arikawa/v3/gateway"
	"github.com/diamondburned/arikawa/v3/state"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/pkg/flow"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

type fakeSleeper struct {
	plugin.PluginInstance
	asleep bool
	err    error
}

func (f *fakeSleeper) Asleep(ctx context.Context) (bool, error) { return f.asleep, f.err }

type connectedSessions struct{ session *state.State }

func (connectedSessions) AppIDs() []string { return []string{"app"} }

func (s connectedSessions) AppSession(ctx context.Context, appID string) (*state.State, error) {
	return s.session, nil
}

func (s connectedSessions) connect(sessionID string) {
	s.session.Session.Handler.Call(&gateway.ReadyEvent{SessionID: sessionID})
}

func sleepListener(eventType model.EventListenerType) *model.EventListener {
	return &model.EventListener{
		ID:      string(eventType),
		AppID:   "app",
		Source:  model.EventSourceDiscord,
		Type:    eventType,
		Enabled: true,
		FlowSource: flow.FlowData{
			Nodes: []flow.FlowNode{
				{ID: "entry", Type: flow.FlowNodeTypeEntryEvent, Data: flow.FlowNodeData{EventType: string(eventType), Description: "test"}},
				{ID: "log", Type: flow.FlowNodeTypeActionLog, Data: flow.FlowNodeData{LogLevel: provider.LogLevelInfo, LogMessage: string(eventType)}},
			},
			Edges: []flow.FlowEdge{{Source: "entry", Target: "log"}},
		},
	}
}

func TestSleepWatcher(t *testing.T) {
	listeners := &fakeScheduleListenerStore{
		lastRuns: make(map[string]time.Time),
		listeners: []*model.EventListener{
			sleepListener(model.EventListenerTypeChatbotSleep),
			sleepListener(model.EventListenerTypeChatbotWake),
		},
	}
	logs := &fakeLogStore{entries: make(chan model.LogEntry, 10)}
	e := newScheduleTestEngine(listeners, logs)
	sessions := connectedSessions{state.New("Bot test")}
	w := newSleepWatcher(e, sessions)
	sleeper := &fakeSleeper{}

	const sleeps, wakes = "chatbot_sleep", "chatbot_wake"
	check := func(step, want string) {
		t.Helper()
		w.check(t.Context())
		if want == "" {
			// Flows run in their own goroutine, so a wrong one could be late.
			select {
			case entry := <-logs.entries:
				t.Fatalf("%s: ran %s, want nothing", step, entry.Message)
			case <-time.After(50 * time.Millisecond):
			}
			return
		}
		select {
		case entry := <-logs.entries:
			if entry.Message != want {
				t.Fatalf("%s: ran %s, want %s", step, entry.Message, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: %s didn't run", step, want)
		}
	}

	sessions.connect("first")
	check("before the listeners are loaded", "")
	e.populate(t.Context())
	check("an app without a chatbot", "")
	app := e.appForID("app")
	app.pluginInstances["chatbot"] = &pluginInstance{instance: sleeper}
	sessions.connect("")
	check("not connected", "")

	sleeper.asleep = true
	sessions.connect("first")
	check("starts while it sleeps", sleeps)
	check("still asleep", "")
	sessions.connect("second")
	check("connects anew while it sleeps", sleeps)

	sleeper.err = errors.New("no database")
	check("can't tell", "")
	sleeper.err, sleeper.asleep = nil, false
	check("wakes up", wakes)
	check("still awake", "")
	sessions.connect("third")
	check("connects anew while it's awake", wakes)

	sleeper.asleep = true
	check("falls asleep", sleeps)
	delete(app.pluginInstances, "chatbot")
	check("turned off while it sleeps", wakes)
	check("still off", "")
}
