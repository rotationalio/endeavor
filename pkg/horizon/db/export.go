package db

import (
	"errors"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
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
		capabilities *horizon.Capabilities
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
		Input: horizon.Schema{
			MimeType: task.InputType,
			Schema:   "", //TODO: implement these schemas from experiment IO
		},
		Output: horizon.Schema{
			MimeType: task.OutputType,
			Schema:   "", //TODO: implement these schemas from experiment IO
		},
		LLM: horizon.LLM{
			Slug:   llm.Slug,
			Params: llm.GetParameters(),
		},
		Prompts:      exportPrompts(experiment.Prompts),
		Capabilities: capabilities,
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

func exportCapabilities(txn ExportTxn, capabilities *models.ExperimentCapabilities) (*horizon.Capabilities, error) {
	configCapabilities := &horizon.Capabilities{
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
func ExportClient(client any) (*client.Config, error) {
	switch v := client.(type) {
	case *mcp.Client:
		return exportMCPClientConfig(v)
	case mcp.Client:
		// Do not copy the full struct by value (vet: Client embeds a mutex). Export uses Integration only.
		return exportMCPClientConfig(&mcp.Client{Integration: v.Integration})
	case inference.Client:
		return exportInferenceClient(v)
	default:
		return nil, fmt.Errorf("cannot export client: unknown type: %T", client)
	}
}

// exportInferenceClient exports the inference client to a client horizon.
func exportInferenceClient(client inference.Client) (*client.Config, error) {
	return client.Export()
}

// exportMCPClientConfig exports the MCP client to a client horizon.
func exportMCPClientConfig(c *mcp.Client) (*client.Config, error) {
	if c == nil {
		return nil, errors.New("cannot export client: nil mcp client")
	}
	return &client.Config{
		ID:       c.Integration.ID,
		Type:     enum.ClientTypeMCP,
		Name:     c.Integration.Name,
		Endpoint: c.Integration.Endpoint,
	}, nil
}
