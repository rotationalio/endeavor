package mcp

import (
	"context"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/wait"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

var (
	// gwSingleton is the package gateway pointer. Call sites should use [SnapshotGateway]
	// instead of reading gwSingleton directly so concurrent [Shutdown] does not race with loads
	// of this pointer.
	gwSingleton *Gateway
	gwMu        sync.RWMutex // controls concurrent access to gwSingleton
	initonce    sync.Once
	startonce   sync.Once
	initerr     error

	// tracer instruments MCP operations in this package.
	tracer = otel.Tracer("go.rtnl.ai/endeavor/mcp")

	// Used to track the ID of the controller task so it can be cancelled on shutdown.
	controllerMu     sync.Mutex
	controllerTaskID int64
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	config    config.MCPConfig
	store     *store.Store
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
func Initialize(st *store.Store) error {
	initonce.Do(func() {
		conf, err := config.Get()
		if err != nil {
			initerr = err
			return
		}
		gwMu.Lock()
		defer gwMu.Unlock()
		gwSingleton = &Gateway{
			config:            conf.MCP,
			store:             st,
			sdkClient:         newGatewayClient(),
			registrationStore: oauthclient.NewRegistrationStore(),
			oauthWait:         wait.NewRegistry[ulid.ULID](wait.DefaultTTL),
			oauthPublicOrigin: conf.Origin,
		}
		initerr = registerWorkers(st)
	})
	return initerr
}

// Starts the mcp gateway; is a no-op if run more than one time. Must be run
// after the store and queue are healthy and connected. [Initialize] must be
// called before calling Start, otherwise Start will panic.
func Start() {
	startonce.Do(func() {
		id, err := daikon.Enqueue(context.Background(), &RefreshControllerTask{Startup: true})
		if err != nil {
			panic(err)
		}
		setControllerTaskID(id)
	})
}

// SnapshotGateway returns the current [*Gateway] and whether it is non-nil.
func SnapshotGateway() (*Gateway, bool) {
	gwMu.RLock()
	defer gwMu.RUnlock()
	return gwSingleton, gwSingleton != nil
}

// Shutdown the mcp package [Gateway] gracefully. Is a no-op if called more than
// one time.
//
// [gwMu] must not be held during [cache.SafeMap.CloseAll]: [Client.Close] calls
// [setIntegrationStatus], which uses [SnapshotGateway] ([gwMu.RLock]). Holding the
// exclusive lock across CloseAll would deadlock the same goroutine.
func Shutdown() {
	cancelControllerTask(context.Background())

	gwMu.Lock()
	if gwSingleton == nil {
		gwMu.Unlock()
		return
	}
	g := gwSingleton
	gwMu.Unlock()

	g.cache.CloseAll(func(_ ulid.ULID, client *Client) { _ = client.Close() })

	gwMu.Lock()
	gwSingleton = nil
	initerr = nil
	gwMu.Unlock()
	initonce = sync.Once{}  // allow re-Initialize in tests
	startonce = sync.Once{} // allow re-Start in tests
}

// setControllerTaskID sets the ID of the controller task so it can be cancelled on shutdown.
func setControllerTaskID(id int64) {
	controllerMu.Lock()
	controllerTaskID = id
	controllerMu.Unlock()
}

// cancelControllerTask cancels the controller task so it does not run again on shutdown.
func cancelControllerTask(ctx context.Context) {
	controllerMu.Lock()
	id := controllerTaskID
	controllerTaskID = 0
	controllerMu.Unlock()
	if id != 0 {
		_ = daikon.Cancel(ctx, id)
	}
}
