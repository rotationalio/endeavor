package horizon

import (
	"io"
	"iter"

	"go.opentelemetry.io/otel"
)

var (
	tracer = otel.Tracer("go.rtnl.ai/endeavor/horizon")
)

//============================================================================
// Interface Definition
//============================================================================

type Importer interface {
	io.Closer
	Agents() iter.Seq[*Agent]
	Tasks() iter.Seq[*Task]
	Err() error
}

type Exporter interface {
	io.Closer
	Agent(...*Agent) error
	Task(...*Task) error
}

//============================================================================
// Import/Export Implementation
//============================================================================

// Transfer the agents and tasks from the source importer to the destination exporter.
func Transfer(src Importer, dst Exporter) error {
	// Transfer the agents from the source importer to the destination exporter.
	for agent := range src.Agents() {
		if err := dst.Agent(agent); err != nil {
			return err
		}
	}

	// Transfer the tasks from the source importer to the destination exporter.
	for task := range src.Tasks() {
		if err := dst.Task(task); err != nil {
			return err
		}
	}

	return src.Err()
}
