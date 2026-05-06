package mcp

import (
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/config"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/wait"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var (
	gw          *Gateway
	gwMu        sync.RWMutex // controls concurrent access to gw
	initonce    sync.Once
	refreshonce sync.Once

	// tracer instruments MCP operations in this package.
	tracer = otel.Tracer("go.rtnl.ai/endeavor/mcp")
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	config    config.MCPConfig
	store     store.Store
	queue     *radish.TaskManager
	sdkClient *mcpsdk.Client
	cache     cache.SafeMap[ulid.ULID, *Client]

	// OAuth state server for MCP integration OAuth.
	registrationStore *oauthclient.RegistrationStore
	oauthWait         *wait.Registry[ulid.ULID]
	oauthConnectJobs  sync.Map
	oauthPublicOrigin string
}

// Initializes the mcp package. Is a no-op if called more than one time.
// oauthPublicOrigin must be [config.Config.Origin] (or equivalent public base URL).
func Initialize(store store.Store, queue *radish.TaskManager) {
	initonce.Do(func() {
		config := config.MustGet()
		gwMu.Lock()
		defer gwMu.Unlock()
		gw = &Gateway{
			config:            config.MCP,
			store:             store,
			queue:             queue,
			sdkClient:         newGatewayClient(),
			registrationStore: oauthclient.NewRegistrationStore(),
			oauthWait:         wait.NewRegistry[ulid.ULID](wait.DefaultTTL),
			oauthPublicOrigin: config.Origin,
		}
	})
}

// Starts the mcp gateway; is a no-op if run more than one time. Must be run
// after the store and queue are healthy and connected.
func Start() {
	refreshonce.Do(func() {
		gwMu.RLock()
		g := gw
		gwMu.RUnlock()

		// [Initialize] is required for a non-nil [gw] before [Start] is used.
		if g == nil {
			panic("mcp: Start called before Initialize")
		}

		// Queue the refresh controller task without a delay to run a refresh
		// cycle immediately
		if err := g.queue.Queue(
			&RefreshControllerTask{
				store:  g.store,
				queue:  g.queue,
				config: g.config,
			},
			radish.WithRetries(3),
			radish.WithBackOff(backoff.NewExponentialBackOff()),
		); err != nil {
			panic(err) // could not queue important refresh task
		}
	})
}

// GatewayAvailable reports whether [Initialize] has run and [Shutdown] has not
// cleared the gateway.
func GatewayAvailable() bool {
	gwMu.RLock()
	defer gwMu.RUnlock()
	return gw != nil
}

// Shutdown the mcp package [Gateway] gracefully. Is a no-op if called more than
// one time.
func Shutdown() {
	gwMu.Lock()
	defer gwMu.Unlock()

	// Inlined nil check (not [GatewayAvailable]) so we do not re-enter the RWMutex
	// with an exclusive [Lock] already held.
	if gw == nil {
		return
	}

	gw.cache.CloseAll(func(_ ulid.ULID, client *Client) { _ = client.Close() })
	gw = nil
	initonce = sync.Once{}    // allow re-Initialize in tests
	refreshonce = sync.Once{} // allow re-Start in tests
}
