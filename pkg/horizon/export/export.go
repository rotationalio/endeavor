package export

import (
	"context"
	"fmt"
	"net/url"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/config"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

var storeInstance store.Store

func Initialize(store store.Store) {
	storeInstance = store
}

//============================================================================
// Export Horizon Task Config
//============================================================================

func ExportHorizonTask(experimentID ulid.ULID) (*config.HorizonTask, error) {
	var (
		txn          txn.Txn
		experiment   *models.Experiment
		task         *models.Task
		llm          *models.LLM
		capabilities *config.AvailableCapabilities
		err          error
	)

	if txn, err = storeInstance.Begin(context.Background(), store.ReadOpts); err != nil {
		return nil, err
	}
	defer txn.Rollback()

	if experiment, err = txn.RetrieveExperiment(experimentID); err != nil {
		return nil, err
	}

	if experiment.AvailableCapabilities != nil {
		if capabilities, err = exportCapabilities(experiment.AvailableCapabilities); err != nil {
			return nil, err
		}
	}

	if task, err = txn.RetrieveTask(experiment.TaskID); err != nil {
		return nil, err
	}

	if llm, err = txn.RetrieveLLM(experiment.LLMID); err != nil {
		return nil, err
	}

	return &config.HorizonTask{
		ID:          task.ID,
		Name:        task.Name,
		Description: task.Description,
		Environment: config.Environment{
			// TODO: get the environment name and version from the experiment's
			// production deployment metadata when implemented.
			Name:    "production",
			Version: 1,
		},
		InputType:    task.InputType,
		InputSchema:  "", //TODO: implement these schemas from experiment IO
		OutputType:   task.OutputType,
		OutputSchema: "", //TODO: implement these schemas from experiment IO
		LLM: config.LLM{
			Slug:        llm.Slug,
			ModelParams: llm.GetParameters(),
		},
		Prompts:               exportPrompts(experiment.Prompts),
		AvailableCapabilities: capabilities,
	}, nil
}

func exportPrompts(prompts models.Prompts) config.Prompts {
	configPrompts := make(config.Prompts, 0, len(prompts))
	for _, prompt := range prompts {
		configPrompts = append(configPrompts, config.Prompt{
			Index:    prompt.Index,
			Role:     prompt.Role,
			Template: prompt.Template,
			Renderer: prompt.Renderer,
		})
	}

	return configPrompts
}

func exportCapabilities(capabilities *models.ExperimentCapabilities) (*config.AvailableCapabilities, error) {
	var (
		txn txn.Txn
		err error
	)

	configCapabilities := &config.AvailableCapabilities{
		Tools:     make([]string, 0, len(capabilities.Tools)),
		Resources: make([]string, 0, len(capabilities.Resources)),
		Prompts:   make([]string, 0, len(capabilities.Prompts)),
	}

	if txn, err = storeInstance.Begin(context.Background(), store.ReadOpts); err != nil {
		return nil, err
	}
	defer txn.Rollback()

	for _, toolID := range capabilities.Tools {
		tool, err := txn.RetrieveMCPTool(toolID)
		if err != nil {
			return nil, err
		}
		configCapabilities.Tools = append(configCapabilities.Tools, tool.Name)
	}

	for _, resourceID := range capabilities.Resources {
		resource, err := txn.RetrieveMCPResource(resourceID)
		if err != nil {
			return nil, err
		}
		configCapabilities.Resources = append(configCapabilities.Resources, resource.Name)
	}

	for _, promptID := range capabilities.Prompts {
		prompt, err := txn.RetrieveMCPPrompt(promptID)
		if err != nil {
			return nil, err
		}
		configCapabilities.Prompts = append(configCapabilities.Prompts, prompt.Name)
	}

	return configCapabilities, txn.Commit()
}

//============================================================================
// Export Client
//============================================================================

// ExportClient exports any client handled by the clients package to a client config.
func ExportClient(client any) (*config.ClientConfig, error) {
	switch v := client.(type) {
	case *mcpsdk.ClientSession:
		return exportMCPClientConfig(v)
	case mcpsdk.ClientSession:
		return exportMCPClientConfig(&v)
	case inference.Client:
		return exportInferenceClient(v)
	default:
		return nil, fmt.Errorf("cannot export client: unknown type: %T", client)
	}
}

// exportInferenceClient exports the inference client to a client config.
func exportInferenceClient(client inference.Client) (*config.ClientConfig, error) {
	return client.Export()
}

// exportMCPClientConfig exports the MCP client to a client config.
func exportMCPClientConfig(client *mcpsdk.ClientSession) (*config.ClientConfig, error) {
	var (
		id          *ulid.ULID
		integration *models.Integration
		url         *url.URL
		err         error
	)

	if id = mcp.ReverseLookup(client.ID()); id == nil {
		return nil, errors.ErrSessionNotFound
	}

	if integration, err = storeInstance.RetrieveIntegration(context.Background(), *id); err != nil {
		return nil, err
	}

	if url, err = url.Parse(integration.Endpoint); err != nil {
		return nil, err
	}

	return &config.ClientConfig{
		ID:       *id,
		Type:     enum.ClientTypeMCP,
		Name:     integration.Name,
		Endpoint: *url,
	}, nil
}
