package api

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServeAnswersOpenRequestsOnShutdown(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := l.Addr().String()
	require.NoError(t, l.Close())

	started := make(chan struct{})
	s := &APIServer{mux: http.NewServeMux()}
	s.mux.HandleFunc("/up", func(w http.ResponseWriter, r *http.Request) {})
	s.mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("done"))
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- s.Serve(ctx, address, 5*time.Second) }()
	require.Eventually(t, func() bool {
		res, err := http.Get("http://" + address + "/up")
		if err != nil {
			return false
		}
		return res.Body.Close() == nil
	}, 5*time.Second, 10*time.Millisecond)

	body := make(chan string, 1)
	go func() {
		res, err := http.Get("http://" + address + "/slow")
		if err != nil {
			body <- err.Error()
			return
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		body <- string(b)
	}()
	<-started
	cancel()

	assert.NoError(t, <-served)
	assert.Equal(t, "done", <-body)
}
