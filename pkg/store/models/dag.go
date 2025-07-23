package models

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"go.rtnl.ai/ulid"
)

// DAG refers to a Directed Acyclic Graph that defines an automated workflow. Most DAGs
// resemble linear pipelines with one or two LLM calls, but it's also possible to
// define more complex workflows with conditional branches and guardrails. The DAG must
// have one starting node that takes in the initial input and one ending node that
// produces a final output.
type DAG struct {
	Start ulid.ULID                 `json:"start"` // The ID of the starting node in the DAG
	End   ulid.ULID                 `json:"end"`   // The ID of the ending node in the DAG
	Nodes map[ulid.ULID]*DAGNode    `json:"nodes"` // Nodes in the DAG
	Edges map[ulid.ULID][]ulid.ULID `json:"edges"` // Edges between nodes in the DAG
}

type dagIter struct {
	dag     *DAG
	current ulid.ULID
}

func (d *DAG) Iter() DAGIterator {
	return &dagIter{
		dag:     d,
		current: d.Start,
	}
}

func (i *dagIter) Next() bool {
	if i.current.IsZero() {
		return false
	}

	// We're assuming linear DAGs for now
	if next, ok := i.dag.Edges[i.current]; ok && len(next) > 0 {
		i.current = next[0]
	}

	return true
}

func (i *dagIter) Get() *DAGNode {
	if node, ok := i.dag.Nodes[i.current]; ok {
		return node
	}
	return nil
}

type DAGIterator interface {
	Next() bool
	Get() *DAGNode
}

// Add an LLM node to the DAG.
func (d *DAG) AddLLMCall(after *DAGNode, call *LLMCall) ulid.ULID {
	if d.Nodes == nil {
		d.Nodes = make(map[ulid.ULID]*DAGNode)
		d.Edges = make(map[ulid.ULID][]ulid.ULID)
	}

	node := &DAGNode{
		ID:   ulid.Make(),
		Spec: &DAGSpecUnion{LLMCall: call},
	}

	if len(d.Nodes) == 0 {
		d.Start = node.ID
		d.End = node.ID
		d.Nodes[node.ID] = node
		d.Edges[node.ID] = []ulid.ULID{}
		return node.ID
	}

	if after == nil {
		// If no after node is specified, add to the end of the DAG
		d.Edges[d.End] = append(d.Edges[d.End], node.ID)
		d.Nodes[node.ID] = node
		d.End = node.ID
	} else {
		d.Nodes[after.ID] = after
		if _, ok := d.Edges[after.ID]; !ok {
			d.Edges[after.ID] = []ulid.ULID{}
		}
		d.Edges[after.ID] = append(d.Edges[after.ID], node.ID)
		d.Nodes[node.ID] = node
		if d.End == after.ID {
			d.End = node.ID
		}
	}

	return node.ID
}

// Return the status of the DAG which is the status of the final node.
func (d *DAG) Status() enum.ResultType {
	if len(d.Nodes) == 0 {
		return enum.ResultUnexecuted
	}

	if endNode, ok := d.Nodes[d.End]; ok {
		if endNode.Result != nil {
			return endNode.Result.Status
		}
	}

	return enum.ResultUnexecuted
}

// DAGNode is a single node in a Directed Acyclic Graph (DAG).
type DAGNode struct {
	ID     ulid.ULID     `json:"id"`               // Unique identifier for the node
	Spec   *DAGSpecUnion `json:"spec"`             // Specifications for the node
	Result *NodeResult   `json:"result,omitempty"` // Result of the node execution
}

// DAGSpecUnion is a union type that can hold different specifications for how to
// resolve a node's inputs and produce its outputs.
// TODO: Support RPC calls, user-defined functions, etc.
type DAGSpecUnion struct {
	LLMCall *LLMCall `json:"llm_call,omitempty"`
}

// LLMCall defines all the information needed to make an LLM call.
type LLMCall struct {
	ModelID          ulid.ULID       `json:"model_id"`           // The ID of the model in the database
	PromptTemplateID ulid.ULID       `json:"prompt_template_id"` // The ID of the prompt template in the database
	ModelParams      ModelParameters `json:"model_parameters"`   // Parameters to pass to the model
	model            *Model
	promptTemplate   *PromptTemplate
}

// SetModel sets the model for the LLM call.
func (l *LLMCall) SetModel(model *Model) {
	l.model = model
}

// GetModel returns the model for the LLM call.
func (l *LLMCall) GetModel() (*Model, error) {
	if l.model == nil {
		return nil, errors.ErrMissingAssociation
	}
	return l.model, nil
}

// SetPromptTemplate sets the prompt template for the LLM call.
func (l *LLMCall) SetPromptTemplate(prompt *PromptTemplate) {
	l.promptTemplate = prompt
}

// GetPromptTemplate returns the prompt template for the LLM call.
func (l *LLMCall) GetPromptTemplate() (*PromptTemplate, error) {
	if l.promptTemplate == nil {
		return nil, errors.ErrMissingAssociation
	}
	return l.promptTemplate, nil
}

// NodeResult contains the results of a node's execution in a DAG.
type NodeResult struct {
	GenerationID ulid.ULID       `json:"generation_id,omitempty"` // The ID of the generation result for this node for LLM calls
	Status       enum.ResultType `json:"status"`                  // Final status of the node execution (e.g. failure, success, unexecuted)
	Inputs       map[string]any  `json:"inputs"`                  // Inputs to the node
	Outputs      map[string]any  `json:"outputs"`                 // Outputs from the node
	StartedAt    time.Time       `json:"started_at"`              // Timestamp when the node execution started
	FinishedAt   time.Time       `json:"finished_at"`             // Timestamp when the node execution finished
	generation   *Generation
}

// SetGeneration sets the generation for the node result.
func (n *NodeResult) SetGeneration(gen *Generation) {
	n.generation = gen
	if gen != nil {
		n.GenerationID = gen.ID
	}
}

// GetGeneration returns the generation for the node result or nil if not set.
func (n *NodeResult) GetGeneration() *Generation {
	return n.generation
}
