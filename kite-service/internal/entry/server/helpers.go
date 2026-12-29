package server

import (
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/diamondburned/arikawa/v3/api"
	"github.com/diamondburned/arikawa/v3/utils/httputil"
	"github.com/kitecloud/kite/kite-service/internal/config"
	"github.com/kitecloud/kite/kite-service/internal/core/engine"
	"github.com/kitecloud/kite/kite-service/pkg/provider"
)

func patchDiscordProxyURL(cfg *config.Config) {
	if cfg.Discord.ProxyURL == "" {
		return
	}

	slog.Info("Using Proxy for Discord API", "url", cfg.Discord.ProxyURL)

	httputil.Retries = 10

	api.BaseEndpoint = cfg.Discord.ProxyURL
	api.Endpoint = api.BaseEndpoint + api.Path + "/"
	api.EndpointGateway = api.Endpoint + "gateway"
	api.EndpointGatewayBot = api.EndpointGateway + "/bot"
	api.EndpointApplications = api.Endpoint + "applications/"
	api.EndpointChannels = api.Endpoint + "channels/"
	api.EndpointGuilds = api.Endpoint + "guilds/"
	api.EndpointUsers = api.Endpoint + "users/"
	api.EndpointWebhooks = api.Endpoint + "webhooks/"
	api.EndpointInvites = api.Endpoint + "invites/"
	api.EndpointInteractions = api.Endpoint + "interactions/"
	api.EndpointStageInstances = api.Endpoint + "stage-instances/"
	api.EndpointMe = api.Endpoint + "users/@me"
	api.EndpointAuth = api.Endpoint + "auth/"
	api.EndpointLogin = api.EndpointAuth + "login"
	api.EndpointTOTP = api.EndpointAuth + "mfa/totp"
}

// configureHTTPTransport raises the idle connection limits on the default
// transport.
//
// Every arikawa api.Client is built from a zero-value http.Client, so they all
// share http.DefaultTransport and its connection pool. That part is fine, but
// DefaultTransport leaves MaxIdleConnsPerHost at the package default of 2:
// under any sustained parallel load to discord.com, all but two connections
// are closed after each request and have to redo the TLS handshake next time.
//
// MaxIdleConns has to move with it. Leaving the total at its default of 100
// while allowing more per host just means one host can starve the pool.
//
// The engine's outbound HTTP client has a copy of this transport, see
// publicTransport.
func configureHTTPTransport(cfg *config.Config) {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		slog.Warn("Default HTTP transport is not *http.Transport, skipping connection pool tuning")
		return
	}

	// Defaults live in default.toml, which is always the base config layer.
	// Restating them here would just be a second source of truth, so a
	// non-positive value means "leave Go's default alone" instead.
	if cfg.HTTP.MaxIdleConns > 0 {
		transport.MaxIdleConns = cfg.HTTP.MaxIdleConns
	}
	if cfg.HTTP.MaxIdleConnsPerHost > 0 {
		transport.MaxIdleConnsPerHost = cfg.HTTP.MaxIdleConnsPerHost
	}

	// Go leaves MaxConnsPerHost unlimited, which means a burst of concurrent
	// requests opens one socket each. On a cold start that produced thousands
	// of simultaneous connections to a single host, which upstream served at a
	// few requests per second -- almost certainly throttling what looks like a
	// connection flood. Bounding it makes the requests queue locally and go
	// out at a sane rate instead, which is both faster end to end and far less
	// hostile to whatever is on the other side.
	if cfg.HTTP.MaxConnsPerHost > 0 {
		transport.MaxConnsPerHost = cfg.HTTP.MaxConnsPerHost
	}

	slog.Info(
		"Configured HTTP connection pool",
		slog.Int("max_idle_conns", transport.MaxIdleConns),
		slog.Int("max_idle_conns_per_host", transport.MaxIdleConnsPerHost),
		slog.Int("max_conns_per_host", transport.MaxConnsPerHost),
	)
}

// warnUnverifiedBillingWebhook reports that /v1/billing/webhook is unconfigured
// and rejecting incoming requests.
//
// The endpoint requires billing.lemonsqueezy_signing_secret to verify webhook
// signatures. With the secret unset, the handler fails closed and rejects all
// incoming events with 401 Unauthorized so unauthenticated or forged requests
// cannot grant entitlements.
func warnUnverifiedBillingWebhook(cfg *config.Config) {
	if cfg.Billing.LemonSqueezySigningSecret != "" {
		return
	}

	slog.Warn(
		"No billing.lemonsqueezy_signing_secret configured: /v1/billing/webhook " +
			"will reject all incoming events. Set the secret to enable billing " +
			"webhook processing.",
	)
}

// warnUnverifiedPaddleWebhook reports that /v1/billing/webhook rejects all
// events of Paddle because it's configured without a webhook secret.
func warnUnverifiedPaddleWebhook(cfg *config.Config) {
	if cfg.Billing.Paddle.APIKey == "" || cfg.Billing.Paddle.WebhookSecret != "" {
		return
	}

	slog.Warn(
		"No billing.paddle.webhook_secret configured: /v1/billing/webhook " +
			"will reject all events from Paddle.",
	)
}

// engineHTTPTimeout bounds an outbound flow request end to end.
//
// The request is already tied to the flow context, whose deadline is shorter
// than this, so in normal operation the context wins. This is the backstop for
// any caller that reaches the client without a deadline.
const engineHTTPTimeout = 30 * time.Second

// engineHTTPClient is for requests to URLs users give, like those of the HTTP
// request block. It can't reach the internal network, where the database is. An
// egress proxy has to refuse that itself.
func engineHTTPClient(cfg *config.Config) *http.Client {
	client := &http.Client{Timeout: engineHTTPTimeout}

	if cfg.Engine.HTTPProxyURL == "" {
		client.Transport = publicTransport()
		return client
	}

	proxyURL, err := url.Parse(cfg.Engine.HTTPProxyURL)
	if err != nil {
		slog.With("error", err).Error("Failed to parse proxy URL")
		return nil
	}

	slog.Info("Using HTTP proxy for Engine", "url", cfg.Engine.HTTPProxyURL)
	client.Transport = &http.Transport{Proxy: http.ProxyURL(proxyURL)}
	return client
}

// flowAIDecisions is the decision model that checks Flow AI prompts, or nil
// without an OpenRouter key. The calls are Voidlink's own, so they skip the
// egress proxy of flow requests.
func flowAIDecisions(cfg *config.Config) provider.DecisionProvider {
	if cfg.OpenRouter.APIKey == "" {
		return nil
	}
	return engine.NewDecisionProvider(http.DefaultClient, cfg.OpenRouter.APIKey)
}
