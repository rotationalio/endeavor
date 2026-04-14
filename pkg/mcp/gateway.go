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
	initonce    sync.Once
	refreshonce sync.Once
	shutdownMu  sync.Mutex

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
		config := config.Get()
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

// GatewayAvailable reports whether [Initialize] has run and [Shutdown] has not
// cleared the gateway.
func GatewayAvailable() bool {
	return gw != nil
}

// Shutdown the mcp package [Gateway] gracefully. Is a no-op if called more than
// one time.
func Shutdown() {
	shutdownMu.Lock()
	defer shutdownMu.Unlock()
	if GatewayAvailable() {
		gw.cache.CloseAll(func(_ ulid.ULID, client *Client) { _ = client.Close() })
		gw = nil
		initonce = sync.Once{}    // allow re-Initialize in tests
		refreshonce = sync.Once{} // allow re-Start in tests
	}
}
