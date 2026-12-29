package server

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestIsPublicAddr(t *testing.T) {
	for _, addr := range []string{
		"1.1.1.1", "162.159.128.233", "172.15.0.1", "172.32.0.1", "2606:4700::1111", "::ffff:1.1.1.1",
	} {
		assert.True(t, isPublicAddr(netip.MustParseAddr(addr)), addr)
	}
	for _, addr := range []string{
		"127.0.0.1", "127.1.2.3", "0.0.0.0", "0.1.2.3", "10.0.0.1", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		"169.254.169.254", "100.64.0.1", "198.18.0.1", "224.0.0.1", "255.255.255.255",
		"::", "::1", "fe80::1", "fe80::1%eth0", "fc00::1", "fd00::1", "ff02::1",
		"::ffff:127.0.0.1", "::ffff:192.168.1.1", "::127.0.0.1", "64:ff9b::7f00:1", "2002:7f00:1::",
	} {
		assert.False(t, isPublicAddr(netip.MustParseAddr(addr)), addr)
	}
}

func TestEngineHTTPClientRefusesPrivateAddresses(t *testing.T) {
	reached := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	defer srv.Close()
	// It would get around the check.
	t.Setenv("HTTP_PROXY", srv.URL)

	client := engineHTTPClient(&config.Config{})
	for _, url := range []string{
		srv.URL,
		strings.Replace(srv.URL, "127.0.0.1", "localhost", 1),
		strings.Replace(srv.URL, "127.0.0.1", "[::ffff:127.0.0.1]", 1),
		strings.Replace(srv.URL, "127.0.0.1", "0.0.0.0", 1),
	} {
		_, err := client.Get(url)
		assert.ErrorIs(t, err, errPrivateAddress, url)
	}
	assert.False(t, reached)

	// Voidlink's own requests, like to its storage, still can.
	_, err := http.DefaultClient.Get(srv.URL)
	assert.NoError(t, err)
	assert.True(t, reached)
}
