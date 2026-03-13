package db

import (
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// ExportTxn is a copy of the [txn.Txn] interface that only includes the methods
// needed for exporting an experiment to a [horizon.Task].
type ExportTxn interface {
	RetrieveExperiment(id any) (*models.Experiment, error)
	RetrieveIntegration(id ulid.ULID) (*models.Integration, error)
	RetrieveLLM(id any) (*models.LLM, error)
	RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error)
	RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error)
	RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error)
	RetrieveTask(id any) (*models.Task, error)
}

// Ensure ExportTxn is implemented by [txn.Txn].
var _ ExportTxn = (txn.Txn)(nil)

func Export(txn ExportTxn, experimentID ulid.ULID) (*horizon.Task, error) {
	var (
		experiment   *models.Experiment
		task         *models.Task
		llm          *models.LLM
		capabilities *horizon.AvailableCapabilities
		err          error
	)

	if experiment, err = txn.RetrieveExperiment(experimentID); err != nil {
		return nil, err
	}

	if experiment.AvailableCapabilities != nil {
		if capabilities, err = exportCapabilities(txn, experiment.AvailableCapabilities); err != nil {
			return nil, err
		}
	}

	if task, err = txn.RetrieveTask(experiment.TaskID); err != nil {
		return nil, err
	}

	if llm, err = txn.RetrieveLLM(experiment.LLMID); err != nil {
		return nil, err
	}

	return &horizon.Task{
		ID:          task.ID,
		Name:        task.Name,
		Description: task.Description,
		Environment: horizon.Environment{
			// TODO: get the environment name and version from the experiment's
			// production deployment metadata when implemented.
			Name:    "production",
			Version: 1,
		},
		InputType:    task.InputType,
		InputSchema:  "", //TODO: implement these schemas from experiment IO
		OutputType:   task.OutputType,
		OutputSchema: "", //TODO: implement these schemas from experiment IO
		LLM: horizon.LLM{
			Slug:        llm.Slug,
			ModelParams: llm.GetParameters(),
		},
		Prompts:               exportPrompts(experiment.Prompts),
		AvailableCapabilities: capabilities,
	}, nil
}

func exportPrompts(prompts models.Prompts) horizon.Prompts {
	configPrompts := make(horizon.Prompts, 0, len(prompts))
	for _, prompt := range prompts {
		configPrompts = append(configPrompts, horizon.Prompt{
			Index:    prompt.Index,
			Role:     prompt.Role,
			Template: prompt.Template,
			Renderer: prompt.Renderer,
		})
	}

	return configPrompts
}

func exportCapabilities(txn ExportTxn, capabilities *models.ExperimentCapabilities) (*horizon.AvailableCapabilities, error) {
	configCapabilities := &horizon.AvailableCapabilities{
		Tools:     make([]string, 0, len(capabilities.Tools)),
		Resources: make([]string, 0, len(capabilities.Resources)),
		Prompts:   make([]string, 0, len(capabilities.Prompts)),
	}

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

	return configCapabilities, nil
}

//============================================================================
// Export Client
//============================================================================

// ExportClient exports any client handled by the clients package to a client horizon.
func ExportClient(txn ExportTxn, client any) (*horizon.ClientConfig, error) {
	switch v := client.(type) {
	case *mcpsdk.ClientSession:
		return exportMCPClientConfig(txn, v)
	case mcpsdk.ClientSession:
		return exportMCPClientConfig(txn, &v)
	case inference.Client:
		return exportInferenceClient(v)
	default:
		return nil, fmt.Errorf("cannot export client: unknown type: %T", client)
	}
}

// exportInferenceClient exports the inference client to a client horizon.
func exportInferenceClient(client inference.Client) (*horizon.ClientConfig, error) {
	return client.Export()
}

// exportMCPClientConfig exports the MCP client to a client horizon.
func exportMCPClientConfig(txn ExportTxn, client *mcpsdk.ClientSession) (*horizon.ClientConfig, error) {
	id := mcp.ReverseLookup(client.ID())
	if id == nil {
		return nil, errors.ErrSessionNotFound
	}

	integration, err := txn.RetrieveIntegration(*id)
	if err != nil {
		return nil, err
	}

	return &horizon.ClientConfig{
		ID:       *id,
		Type:     enum.ClientTypeMCP,
		Name:     integration.Name,
		Endpoint: integration.Endpoint,
	}, nil
}
