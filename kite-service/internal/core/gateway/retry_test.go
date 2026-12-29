package gateway

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/diamondburned/arikawa/v3/utils/httputil/httpdriver"
	"github.com/kitecloud/kite/kite-service/internal/model"
	"github.com/kitecloud/kite/kite-service/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type fakeRetryLogStore struct {
	store.LogStore
	entries []model.LogEntry
}

func (s *fakeRetryLogStore) CreateLogEntry(ctx context.Context, entry model.LogEntry) error {
	s.entries = append(s.entries, entry)
	return nil
}

type fakeRequirementsStore struct{ store.AppStore }

func (fakeRequirementsStore) AppGatewayRequirements(ctx context.Context, id string) (*store.AppGatewayRequirementsRow, error) {
	return nil, store.ErrNotFound
}

// newRetryGateway is a gateway whose requests to Discord get the status.
func newRetryGateway(t *testing.T, status func() int) (*Gateway, *fakeRetryLogStore) {
	g := newTestGateway(t)
	logs := &fakeRetryLogStore{}
	g.logStore = logs
	g.appStore = fakeRequirementsStore{}
	g.session.Client.Client.Client = httpdriver.WrapClient(http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status(),
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(`{"id":"1"}`)),
			Request:    r,
		}, nil
	})})
	return g, logs
}

func TestComputeIntentsRetriesAfterOutage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		g, logs := newRetryGateway(t, func() int {
			if time.Since(start) < 10*time.Minute {
				return http.StatusServiceUnavailable
			}
			return http.StatusOK
		})

		intents, err := g.computeIntentsWithRetry(g.ctx, g.session)
		require.NoError(t, err)
		assert.NotZero(t, intents)
		assert.Less(t, time.Since(start), 20*time.Minute)
		assert.Len(t, logs.entries, 1)
	})
}

func TestComputeIntentsDoesNotRetryInvalidToken(t *testing.T) {
	requests := 0
	g, _ := newRetryGateway(t, func() int {
		requests++
		return http.StatusUnauthorized
	})

	_, err := g.computeIntentsWithRetry(g.ctx, g.session)
	assert.True(t, isUnauthorized(err))
	assert.Equal(t, 1, requests)
}

func TestComputeIntentsStopsWhenClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, _ := newRetryGateway(t, func() int { return http.StatusServiceUnavailable })
		ctx, cancel := context.WithTimeout(g.ctx, time.Minute)
		defer cancel()

		_, err := g.computeIntentsWithRetry(ctx, g.session)
		assert.Error(t, err)
	})
}
