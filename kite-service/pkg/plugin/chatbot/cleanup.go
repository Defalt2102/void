package chatbot

import (
	"context"
	"log/slog"
	"time"
)

const cleanupInterval = time.Hour

// RunCleanup deletes messages and memories when their time is up, until ctx
// ends. It's for all apps and doesn't need the chatbot to be on, as what it
// kept mustn't stay longer just because it's turned off.
func RunCleanup(ctx context.Context, store Store, cfg MemoryConfig) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		cleanUp(ctx, store, cfg, time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func cleanUp(ctx context.Context, store Store, cfg MemoryConfig, now time.Time) {
	if err := store.DeleteExpiredChatbotMemories(ctx, now); err != nil && ctx.Err() == nil {
		slog.Error("Failed to forget old chatbot memories", slog.String("error", err.Error()))
	}
	if cfg.RetentionDays <= 0 {
		return
	}
	if err := store.DeleteChatbotMessagesBefore(ctx, now.AddDate(0, 0, -cfg.RetentionDays)); err != nil && ctx.Err() == nil {
		slog.Error("Failed to delete old chatbot messages", slog.String("error", err.Error()))
	}
}
