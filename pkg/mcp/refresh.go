package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

const (
	// How often to run the [RefreshControllerTask]
	RefreshControllerRunInterval = 15 * time.Minute
	// How often to refresh an [models.Integration] and related MCP capabilities
	// (such as [models.MCPTool])
	IntegrationRefreshInterval = 8 * time.Hour
)

// ############################################################################
// Refresh Controller Task
// ############################################################################

// Checks all active [models.Integration] to determine if their server data or
// capabilities (such as [models.MCPTool]) require refreshing. If so, it will
// queue an [IntegrationRefreshTask].
type RefreshControllerTask struct {
	store store.Store
	queue *radish.TaskManager
}

// Ensure RefreshControllerTask implements the [radish.Task] interface.
var _ radish.Task = (*RefreshControllerTask)(nil)

// Checks for [models.Integration] that need refreshing and queues an
// [IntegrationRefreshTask] to run if so.
func (t *RefreshControllerTask) Do(ctx context.Context) (err error) {
	log.Debug().Msg("started mcp refresh controller task")

	// List the integrations
	var integrations *models.IntegrationsPage
	if integrations, err = t.store.ListIntegrations(ctx, &models.ULIDCursor{}); err != nil {
		log.Error().Err(err).Msg("could not list the integrations from the store")
		return err
	}

	// If an active integration needs to be refreshed, queue an integration
	// refresh task
	for _, integration := range integrations.Integrations {
		isDisabled := integration.Status == enum.IntegrationStatusDisabled
		isRefreshable := !integration.LastRefresh.Valid || time.Now().After(integration.LastRefresh.Time.Add(IntegrationRefreshInterval))

		if !isDisabled && isRefreshable {
			if err := t.queue.Queue(
				&IntegrationRefreshTask{
					store:         gw.store,
					integrationID: integration.ID,
				},
				radish.WithRetries(3),
				radish.WithBackOff(backoff.NewExponentialBackOff()),
			); err != nil {
				log.Error().Err(err).Str("integration_id", integration.ID.String()).Msg("could not queue integration refresh task")
				return err
			}
		}
	}

	// Schedule this task to run again
	if err := t.queue.Delay(
		RefreshControllerRunInterval,
		&RefreshControllerTask{
			store: t.store,
			queue: t.queue,
		},
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		log.Error().Err(err).Msg("could not schedule next refresh controller task run")
		return err
	}

	log.Debug().Msg("completed mcp refresh controller task")
	return nil
}

// ############################################################################
// Integration Refresh Task
// ############################################################################

// Refreshes an [models.Integration] and related MCP capabilities (such as
// [models.MCPTool])
type IntegrationRefreshTask struct {
	store         store.Store
	integrationID ulid.ULID
}

// Ensure IntegrationRefreshTask implements the [radish.Task] interface.
var _ radish.Task = (*IntegrationRefreshTask)(nil)

// Refreshes the integration and it's capabilities in the store if necessary.
func (t *IntegrationRefreshTask) Do(ctx context.Context) (err error) {
	var (
		txn     txn.Txn
		session *mcpsdk.ClientSession

		// Store integration and capabilities

		integration *models.Integration
		tools       *models.MCPToolPage
		resources   *models.MCPResourcePage
		prompts     *models.MCPPromptPage

		// MCP Server integration and capabilities

		serverIntegration *models.Integration
		serverTools       []*models.MCPTool
		serverResources   []*models.MCPResource
		serverPrompts     []*models.MCPPrompt
	)

	log.Debug().Str("integration_id", t.integrationID.String()).Msg("started mcp integration refresh task")

	// Start a transaction
	if txn, err = t.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
		t.logError(err, "could not begin transaction", false)
		return err
	}
	defer txn.Rollback()

	// Retrieve the integration from the store
	if integration, err = txn.RetrieveIntegration(t.integrationID); err != nil {
		t.logError(err, "could not retrieve the integration from the store", false)
		return err
	}

	// Retrieve the integration's capabilities from the store
	if tools, err = txn.ListMCPTools(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp tools from the store", false)
		return err
	}
	integration.SetTools(tools.Tools)

	if resources, err = txn.ListMCPResources(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp resources from the store", false)
		return err
	}
	integration.SetResources(resources.Resources)

	if prompts, err = txn.ListMCPPrompts(t.integrationID, nil); err != nil {
		t.logError(err, "could not list mcp prompts from the store", false)
		return err
	}
	integration.SetPrompts(prompts.Prompts)

	// Get a client session
	if session, err = gw.sessions.GetOrCreate(t.integrationID); err != nil {
		t.logError(err, "could not get or create client session", false)
		return err
	}

	// Session health check
	if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
		// Close/delete the old session
		session.Close()
		gw.sessions.Delete(t.integrationID)

		// Create a brand new session
		if session, err = gw.sessions.GetOrCreate(t.integrationID); err != nil {
			t.logError(err, "could not get or create client session", false)
			return err
		}

		// Session health check two
		if err = session.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
			t.logError(err, "could not ping mcp server after creating a new session", false)

			// Close/delete the session again
			session.Close()
			gw.sessions.Delete(t.integrationID)

			// Update the integration status to 'error'
			integration.Status = enum.IntegrationStatusError
			if uerr := txn.UpdateIntegration(integration); err != nil {
				t.logError(uerr, "error updating integration status", false)
			}

			return err
		}
	}

	// Create a new integration with the server details
	serverIntegration = t.createServerIntegration(session.InitializeResult(), integration)

	// Get the server's capabilities
	if serverTools, err = ListTools(integration); err != nil {
		t.logError(err, "could not list mcp server tools", false)
		return err
	}
	serverIntegration.SetTools(serverTools)

	if serverResources, err = ListResources(integration); err != nil {
		t.logError(err, "could not list mcp server resources", false)
		return err
	}
	serverIntegration.SetResources(serverResources)

	if serverPrompts, err = ListPrompts(integration); err != nil {
		t.logError(err, "could not list mcp server prompts", false)
		return err
	}
	serverIntegration.SetPrompts(serverPrompts)

	// Merkle tree hashing
	merkleOld := t.merkleMap(integration)
	merkleNew := t.merkleMap(serverIntegration)

	// Root hash comparison
	if !bytes.Equal(merkleOld[merkleKeyRoot], merkleNew[merkleKeyRoot]) {
		// Integration comparison
		if !bytes.Equal(merkleOld[merkleKeyIntegration], merkleNew[merkleKeyIntegration]) {
			if err = txn.UpdateIntegration(serverIntegration); err != nil {
				t.logError(err, "could not update mcp integration in the store", false)
				return err
			}
		}

		// Tools comparison(s)
		if !bytes.Equal(merkleOld[merkleKeyTools], merkleNew[merkleKeyTools]) {
			// TODO compare all of the tools creating/updating/deleting as needed
			// XXX: Create a helper function that will take two `map[ulid.ULID]struct{Name:string,Hash:[]byte}` and will
			// first eliminate the matching hashes in both maps, then compare the non-matching hashes by Name; those
			// only in the server's list will be created, those only in the store's list will be deleted, and those which
			// are in both will be updated.
		}

		// Resources comparison(s)
		if !bytes.Equal(merkleOld[merkleKeyResources], merkleNew[merkleKeyResources]) {
			// TODO compare all of the resources creating/updating/deleting as needed
			// XXX: Create a helper function that will take two `map[ulid.ULID]struct{Name:string,Hash:[]byte}` and will
			// first eliminate the matching hashes in both maps, then compare the non-matching hashes by Name; those
			// only in the server's list will be created, those only in the store's list will be deleted, and those which
			// are in both will be updated.
		}

		// Prompts comparison(s)
		if !bytes.Equal(merkleOld[merkleKeyPrompts], merkleNew[merkleKeyPrompts]) {
			// TODO compare all of the prompts creating/updating/deleting as needed
			// XXX: Create a helper function that will take two `map[ulid.ULID]struct{Name:string,Hash:[]byte}` and will
			// first eliminate the matching hashes in both maps, then compare the non-matching hashes by Name; those
			// only in the server's list will be created, those only in the store's list will be deleted, and those which
			// are in both will be updated.
		}
	}

	txn.Commit()

	log.Debug().Str("integration_id", t.integrationID.String()).Msg("completed mcp integration refresh task")
	return nil
}

// Creates a new [models.Integration] by copying static data (such as the
// [models.BaseModel]) from the store integration and updating necessary fields
// with [mcpsdk.InitializeResult] values.
func (t *IntegrationRefreshTask) createServerIntegration(initResult *mcpsdk.InitializeResult, storeIntegration *models.Integration) (integration *models.Integration) {
	var (
		meta, completions, experimental, logging, serverInfo models.JSONB
		err                                                  error
	)

	// Marshal server info and capabilities JSON where needed

	if initResult.GetMeta() != nil {
		if meta, err = json.Marshal(initResult.GetMeta()); err != nil {
			// Meta isn't *that* important that this should fail with an error
			t.logError(err, "could not marshal server meta to json", true)
		}
	}

	if initResult.ServerInfo != nil {
		if serverInfo, err = json.Marshal(initResult.ServerInfo); err != nil {
			// ServerInfo isn't *that* important that this should fail with an error
			t.logError(err, "could not marshal server info to json", true)
		}
	}

	if initResult.Capabilities.Completions != nil {
		completions = models.JSONB("{}")
	}

	if initResult.Capabilities.Experimental != nil {
		experimental = models.JSONB("{}")
	}

	if initResult.Capabilities.Logging != nil {
		logging = models.JSONB("{}")
	}

	// Combine data for server integration
	integration = &models.Integration{
		BaseModel:       storeIntegration.BaseModel,
		Meta:            meta,
		Name:            storeIntegration.Name,
		Endpoint:        storeIntegration.Endpoint,
		Category:        storeIntegration.Category,
		ProtocolVersion: initResult.ProtocolVersion,
		Capabilities: &models.Capabilities{
			Completions:  completions,
			Experimental: experimental,
			Logging:      logging,
			Prompts: &models.PromptCapability{
				ListChanged: initResult.Capabilities.Prompts.ListChanged,
			},
			Resources: &models.ResourceCapability{
				ListChanged: initResult.Capabilities.Resources.ListChanged,
				Subscribe:   initResult.Capabilities.Resources.Subscribe,
			},
			Tools: &models.ToolCapability{
				ListChanged: initResult.Capabilities.Tools.ListChanged,
			},
		},
		ServerInfo:   serverInfo,
		Instructions: sql.NullString{Valid: true, String: initResult.Instructions},
		Status:       storeIntegration.Status,
	}

	return integration
}

// Logs an error, optionally as just a warning.
func (t *IntegrationRefreshTask) logError(err error, msg string, asWarning bool) {
	if asWarning {
		log.Warn().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
		return
	}
	log.Error().Err(err).Str("integration_id", t.integrationID.String()).Msg("integration refresh task error: " + msg)
}

// Key for a map-based Merkle Tree; can be one of the constants defined in this
// package or can be a ULID string.
type merkleKey string

const (
	merkleKeyRoot        merkleKey = "root"
	merkleKeyIntegration merkleKey = "integration"
	merkleKeyTools       merkleKey = "tools"
	merkleKeyResources   merkleKey = "resources"
	merkleKeyPrompts     merkleKey = "prompts"
)

// Returns a map that acts as a Merkle Tree for a [models.Integration].
//
// Keys (see [merkleKey] type):
//   - ULID: holds the hash for an individual capability (tool, resource,
//     prompt, etc.) using that capabilities unique ID
//   - "tools", "resources", "prompts", etc.: hash for the parent node of that
//     capability type
//   - "integration": hash for the integration itself
//   - "root": the root hash of the merkle tree, which combines the integration
//     and capability type parent node hashes
func (t *IntegrationRefreshTask) merkleMap(integration *models.Integration) (hashes map[merkleKey][]byte) {
	// 1 for root node, 1 for integration, 3 for capability parent nodes, 1 for
	// each capability (using lengths)
	hashCount := 1 + 1 + 3 + len(integration.Tools()) + len(integration.Resources()) + len(integration.Prompts())
	hashes = make(map[merkleKey][]byte, hashCount)

	// Hash integration
	hashes[merkleKeyIntegration] = integration.Hash()

	// Hash tools
	toolsHash := sha256.New()
	for _, tool := range integration.Tools() {
		h := tool.Hash()
		hashes[merkleKey(tool.ID.String())] = h
		toolsHash.Write(h)
	}
	hashes[merkleKeyTools] = toolsHash.Sum(nil)

	// Hash resources
	resourcesHash := sha256.New()
	for _, res := range integration.Resources() {
		h := res.Hash()
		hashes[merkleKey(res.ID.String())] = h
		resourcesHash.Write(h)
	}
	hashes[merkleKeyResources] = resourcesHash.Sum(nil)

	// Hash prompts
	promptsHash := sha256.New()
	for _, prompt := range integration.Prompts() {
		h := prompt.Hash()
		hashes[merkleKey(prompt.ID.String())] = h
		promptsHash.Write(h)
	}
	hashes[merkleKeyPrompts] = promptsHash.Sum(nil)

	// Root hash
	root := sha256.New()
	root.Write(hashes[merkleKeyIntegration])
	root.Write(hashes[merkleKeyTools])
	root.Write(hashes[merkleKeyResources])
	root.Write(hashes[merkleKeyPrompts])
	hashes[merkleKeyRoot] = root.Sum(nil)

	return hashes
}
