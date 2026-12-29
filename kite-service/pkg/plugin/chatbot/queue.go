package chatbot

import (
	"cmp"
	"log/slog"
	"runtime/debug"
	"slices"
	"time"

	"github.com/diamondburned/arikawa/v3/discord"
	"github.com/kitecloud/kite/kite-service/pkg/plugin"
)

const (
	// maxQueuedBatches keeps a busy channel from getting answers to messages
	// everyone has moved on from.
	maxQueuedBatches = 5
	maxBatchSize     = 10
	// maxDebounce is how many times the debounce someone who keeps on writing
	// can delay their answer.
	maxDebounce = 5
)

// request is a message that gets an answer.
type request struct {
	msg        Message
	referenced *discord.Message
	// direct is set if it mentions the chatbot or replies to it.
	direct bool
	// pointed is set for direct messages in servers. Each gets its own reply,
	// so it's clear what is answered.
	pointed   bool
	uninvited bool
	optedOut  bool
}

// batch are messages that get one answer together.
type batch struct {
	// userID is who wrote them. Different people never share an answer.
	userID discord.UserID
	// single is set if it only answers one message.
	single   bool
	requests []request
	due      time.Time
	latest   time.Time
}

func (b *batch) uninvited() bool {
	return !slices.ContainsFunc(b.requests, func(r request) bool { return !r.uninvited })
}

// queue are the batches of a channel. One goroutine works on them, one after
// the other, for as long as there are any.
type queue struct {
	batches []*batch
	wake    chan struct{}
}

func (i *instance) enqueue(c plugin.Context, r request, cooldown time.Duration) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.ctx.Err() != nil {
		return
	}

	channelID := r.msg.ChannelID
	q := i.queues[channelID]
	if q == nil {
		q = &queue{wake: make(chan struct{}, 1)}
		i.queues[channelID] = q
		go i.work(c, channelID, q)
	}

	userID := r.msg.AuthorID
	now := i.p.now()
	debounce := i.p.cfg.Behavior.Debounce

	n := -1
	if !r.pointed {
		n = slices.IndexFunc(q.batches, func(b *batch) bool { return b.userID == userID && !b.single })
	}
	if n < 0 {
		if len(q.batches) >= maxQueuedBatches {
			q.batches = q.batches[1:]
		}
		n = len(q.batches)
		q.batches = append(q.batches, &batch{userID: userID, single: r.pointed, latest: now.Add(maxDebounce * debounce)})
	}
	b := q.batches[n]
	b.requests = append(b.requests, r)
	// Events are handled at the same time, so they can come out of order.
	slices.SortFunc(b.requests, func(a, b request) int { return cmp.Compare(a.msg.ID, b.msg.ID) })
	b.requests = b.requests[max(0, len(b.requests)-maxBatchSize):]

	b.due = now.Add(debounce)
	if b.due.After(b.latest) {
		b.due = b.latest
	}
	if ready := i.lastReply[r.msg.AuthorID].Add(cooldown); ready.After(b.due) {
		b.due = ready
	}
	select {
	case q.wake <- struct{}{}:
	default:
	}
}

func (i *instance) work(c plugin.Context, channelID discord.ChannelID, q *queue) {
	for {
		b, wait := i.nextBatch(channelID, q)
		if b != nil {
			i.respondSafely(c, b)
			continue
		}
		if wait < 0 {
			return
		}
		timer := time.NewTimer(wait)
		select {
		case <-i.ctx.Done():
		case <-q.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

// nextBatch takes the first batch that's due off the queue, or returns how
// long to wait for one. A negative wait ends the queue.
func (i *instance) nextBatch(channelID discord.ChannelID, q *queue) (*batch, time.Duration) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if len(q.batches) == 0 || i.ctx.Err() != nil {
		if i.queues[channelID] == q {
			delete(i.queues, channelID)
		}
		return nil, -1
	}
	next := 0
	for n, b := range q.batches {
		if b.due.Before(q.batches[next].due) {
			next = n
		}
	}
	b := q.batches[next]
	if wait := b.due.Sub(i.p.now()); wait > 0 {
		return nil, wait
	}
	q.batches = slices.Delete(q.batches, next, next+1)
	return b, 0
}

// recoverPanic keeps a bug from taking down all apps of the service. Every
// goroutine has to defer it.
func (i *instance) recoverPanic() {
	if r := recover(); r != nil {
		slog.Error("The chatbot panicked", slog.String("app_id", i.appID), slog.Any("error", r), slog.String("stack", string(debug.Stack())))
	}
}

func (i *instance) respondSafely(c plugin.Context, b *batch) {
	defer i.recoverPanic()
	i.respond(c, b)
}

// dropQueued removes deleted messages from the queue.
func (i *instance) dropQueued(channelID discord.ChannelID, ids ...discord.MessageID) {
	i.dropRequests(func(m Message) bool { return m.ChannelID == channelID && slices.Contains(ids, m.ID) })
}

func (i *instance) dropRequests(drop func(Message) bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	for _, q := range i.queues {
		for _, b := range q.batches {
			b.requests = slices.DeleteFunc(b.requests, func(r request) bool { return drop(r.msg) })
		}
		q.batches = slices.DeleteFunc(q.batches, func(b *batch) bool { return len(b.requests) == 0 })
	}
}
