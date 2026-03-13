package mcp

import (
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var (
	gw          *Gateway
	initonce    sync.Once
	refreshonce sync.Once
	shutdownMu  sync.Mutex
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	config config.MCPConfig
	store  store.Store
	queue  *radish.TaskManager
	client *mcpsdk.Client
	cache  cache.DoubleChecked[ulid.ULID, *Client]
}

// Initializes the mcp package. Is a no-op if called more than one time.
func Initialize(store store.Store, queue *radish.TaskManager, config config.MCPConfig) {
	initonce.Do(func() {
		gw = &Gateway{
			config: config,
			store:  store,
			queue:  queue,
			client: newGatewayClient(),
		}
		gw.cache.Initialize()
	})
}

// Starts the mcp gateway; is a no-op if run more than one time. Must be run
// after the store and queue are healthy and connected.
func Start() {
	refreshonce.Do(func() {
		// Queue the refresh controller task without a delay to run a refresh
		// cycle immediately
		if err := gw.queue.Queue(
			&RefreshControllerTask{
				store:  gw.store,
				queue:  gw.queue,
				config: gw.config,
			},
			radish.WithRetries(3),
			radish.WithBackOff(backoff.NewExponentialBackOff()),
		); err != nil {
			panic(err) // could not queue important refresh task
		}
	})
}

// Shutdown the mcp package [Gateway] gracefully. Is a no-op if called more than
// one time.
func Shutdown() {
	shutdownMu.Lock()
	defer shutdownMu.Unlock()
	if gw != nil {
		gw.cache.CloseAll(func(_ ulid.ULID, client *Client) { _ = client.Close() })
		gw = nil
	}
}

// getIntegrationIDForSession returns the integration ID for the cached client whose
// session ID matches, or zero ULID and false if not found (e.g. session not in cache).
func getIntegrationIDForSession(sessionID string) (ulid.ULID, bool) {
	if gw == nil {
		return ulid.ULID{}, false
	}

	return gw.cache.FindKey(func(c *Client) bool {
		return c != nil && c.ClientSession != nil && c.ClientSession.ID() == sessionID
	})
}

// RegisterSessionForTest registers a client in the gateway's cache for use by tests
// (e.g. horizon export tests). Must be called after [Initialize]. If the server is
// not running in testing mode or the gateway is not initialized, this function will panic.
func RegisterSessionForTest(integrationID ulid.ULID, client *Client) {
	// Enforce that the server is running in testing mode
	if !config.Get().IsTesting() {
		panic("RegisterSessionForTest can only be called in testing mode")
	}

	// Ensure the gateway is initialized
	if gw == nil {
		panic("RegisterSessionForTest must be called after Initialize")
	}

	gw.cache.Put(integrationID, client)
}
