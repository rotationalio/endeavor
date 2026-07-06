package models

import "fmt"

// Version is the model package version written into backup JSONL rows and manifests.
const Version = "v1"

// Entry describes one backup-eligible table: physical column names, row factory, and how
// to scan a plain SELECT from that table (some models embed list/join scans on Model.Scan,
// so callers may supply a table-only Scan implementation).
type Entry struct {
	// Table is the physical table name in the database.
	Table string
	// Columns are the physical column names for this table, in scan order.
	Columns []string
	// New returns a new zero-valued instance of the associated Model.
	New func() Model
	// Scan fills the model from a database row using the provided Scanner.
	Scan func(m Model, s Scanner) error
	// OrderBy specifies the default ordering clause (e.g., "id ASC") for backup queries.
	OrderBy string
	// ConflictColumns lists columns used in ON CONFLICT clauses during restore.
	ConflictColumns []string
}

// Registry returns backup tables in a stable order. That order defines how per-table
// hashes are concatenated when computing manifest.archive_sha256.
//
// Order is chosen so plain INSERT restore (single transaction, SET CONSTRAINTS ALL DEFERRED)
// respects foreign keys where possible: parents before children. Notably, tasks (and
// metrics/testcases) precede business_aligned_objectives (bao.task_id → tasks), and
// generations precede experiment_run_tasks (generation_id → generations). The
// agents ↔ BAO cycle (agents.bao_id and bao.agent_id) cannot be linearized; those FKs
// remain DEFERRABLE.
func Registry() []Entry {
	return []Entry{
		entryUsers(),
		entryLLMs(),
		entryAgents(),
		entryTasks(),
		entryMetrics(),
		entryTestCases(),
		entryBAO(),
		entryExperiments(),
		entryExperimentRuns(),
		entryGenerations(),
		entryExperimentRunTasks(),
		entryReviews(),
		entryFeedback(),
		entryIntegrations(),
		entryMCPPrompts(),
		entryMCPResources(),
		entryMCPTools(),
		entryComments(),
		entryMedia(),
		entryNotifications(),
		entrySecrets(),
		entryKeys(),
	}
}

// Lookup returns the registry entry for a physical table name, if any.
func Lookup(table string) (Entry, bool) {
	for _, e := range Registry() {
		if e.Table == table {
			return e, true
		}
	}
	return Entry{}, false
}

//===========================================================================
// Registry Entries
//===========================================================================

// defaultScan returns the result of [Model.Scan].
func defaultScan(m Model, s Scanner) error {
	return m.Scan(s)
}

// entryUsers returns the registry entry for the users table.
func entryUsers() Entry {
	return Entry{
		Table: "users_v1",
		Columns: []string{
			"id", "name", "email", "avatar", "cached", "created", "modified",
		},
		New:             func() Model { return &User{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryLLMs returns the registry entry for the llms table.
func entryLLMs() Entry {
	return Entry{
		Table: "llms_v1",
		Columns: []string{
			"id", "name", "slug", "description", "provider", "author", "published", "license",
			"endpoint", "apikey_ref", "size", "vocab_size", "context_size", "input_cost", "output_cost",
			"tokens_rate", "requests_rate", "created", "modified",
		},
		New:             func() Model { return &LLM{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryAgents returns the registry entry for the agents table.
func entryAgents() Entry {
	return Entry{
		Table: "agents_v1",
		Columns: []string{
			"id", "name", "description", "slug", "bao_id", "created", "modified",
		},
		New: func() Model { return &Agent{} },
		Scan: func(m Model, s Scanner) error {
			return m.(*Agent).ScanSummary(s)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryBAO returns the registry entry for the business_aligned_objectives table.
func entryBAO() Entry {
	return Entry{
		Table: "business_aligned_objectives_v1",
		Columns: []string{
			"id", "agent_id", "task_id", "objectives", "status", "kpis", "end_users", "sponsor", "created", "modified",
		},
		New:             func() Model { return &BAO{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryTasks returns the registry entry for the tasks table.
func entryTasks() Entry {
	return Entry{
		Table: "tasks_v1",
		Columns: []string{
			"id", "agent_id", "name", "slug", "description", "state", "input_type", "output_type", "created", "modified",
		},
		New: func() Model { return &Task{} },
		Scan: func(m Model, s Scanner) error {
			return m.(*Task).ScanSummary(s)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryMetrics returns the registry entry for the metrics table.
func entryMetrics() Entry {
	return Entry{
		Table: "metrics_v1",
		Columns: []string{
			"id", "task_id", "name", "description", "type", "widget", "options", "max_score", "min_score", "step", "created", "modified",
		},
		New:             func() Model { return &Metric{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryTestCases returns the registry entry for the testcases table.
func entryTestCases() Entry {
	return Entry{
		Table: "testcases_v1",
		Columns: []string{
			"id", "task_id", "name", "input_context", "input_type", "expected", "output_type", "created", "modified",
		},
		New:             func() Model { return &TestCase{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryExperiments returns the registry entry for the experiments table.
func entryExperiments() Entry {
	return Entry{
		Table: "experiments_v1",
		Columns: []string{
			"id", "name", "slug", "status", "task_id", "llm_id", "prompts", "model_params", "created", "modified", "available_capabilities",
		},
		New: func() Model { return &Experiment{} },
		Scan: func(m Model, s Scanner) error {
			e := m.(*Experiment)
			return s.Scan(
				&e.ID,
				&e.Name,
				&e.Slug,
				&e.Status,
				&e.TaskID,
				&e.LLMID,
				&e.Prompts,
				&e.ModelParams,
				&e.Created,
				&e.Modified,
				&e.AvailableCapabilities,
			)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryExperimentRuns returns the registry entry for the experiment_runs table.
func entryExperimentRuns() Entry {
	return Entry{
		Table: "experiment_runs_v1",
		Columns: []string{
			"id", "experiment_id", "status", "input_tokens", "output_tokens", "total_cost", "energy_cost", "inference_latency",
			"completed", "failed", "canceled", "scores", "created", "modified",
		},
		New: func() Model { return &Run{} },
		Scan: func(m Model, s Scanner) error {
			r := m.(*Run)
			return s.Scan(
				&r.ID,
				&r.ExperimentID,
				&r.Status,
				&r.InputTokens,
				&r.OutputTokens,
				&r.TotalCost,
				&r.EnergyCost,
				&r.InferenceLatency,
				&r.Completed,
				&r.Failed,
				&r.Canceled,
				&r.Scores,
				&r.Created,
				&r.Modified,
			)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryExperimentRunTasks returns the registry entry for the experiment_run_tasks table.
func entryExperimentRunTasks() Entry {
	return Entry{
		Table: "experiment_run_tasks_v1",
		Columns: []string{
			"run_id", "testcase_id", "generation_id", "status", "error", "created", "modified",
		},
		New:             func() Model { return &RunTask{} },
		Scan:            defaultScan,
		OrderBy:         "run_id, testcase_id",
		ConflictColumns: []string{"run_id", "testcase_id"},
	}
}

// entryGenerations returns the registry entry for the generations table.
func entryGenerations() Entry {
	return Entry{
		Table: "generations_v1",
		Columns: []string{
			"id", "task_id", "experiment_id", "name", "llm_slug", "model_params", "rendered_prompt", "output", "output_type",
			"error", "input_tokens", "output_tokens", "total_tokens", "inference_start", "latency", "api_cost", "energy_cost", "scores", "created", "modified",
		},
		New: func() Model { return &Generation{} },
		Scan: func(m Model, s Scanner) error {
			return m.(*Generation).ScanSummary(s)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryReviews returns the registry entry for the reviews table.
func entryReviews() Entry {
	return Entry{
		Table: "reviews_v1",
		Columns: []string{
			"id", "experiment_id", "user_id", "status", "next_case", "completed", "total", "created", "modified",
		},
		New: func() Model { return &Review{} },
		Scan: func(m Model, s Scanner) error {
			r := m.(*Review)
			var next []byte
			if err := s.Scan(
				&r.ID,
				&r.ExperimentID,
				&r.UserID,
				&r.Status,
				&next,
				&r.Completed,
				&r.Total,
				&r.Created,
				&r.Modified,
			); err != nil {
				return err
			}
			if len(next) == 16 {
				copy(r.NextCase[:], next)
			} else if len(next) != 0 {
				return fmt.Errorf("reviews.next_case: expected 0 or 16 bytes, got %d", len(next))
			}
			return nil
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryFeedback returns the registry entry for the feedback table.
func entryFeedback() Entry {
	return Entry{
		Table: "feedback_v1",
		Columns: []string{
			"id", "generation_id", "user_id", "experiment_id", "testcase_id", "review_id", "run_id", "scores", "created", "modified",
		},
		New:             func() Model { return &Feedback{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryIntegrations returns the registry entry for the integrations table.
func entryIntegrations() Entry {
	return Entry{
		Table: "integrations_v1",
		Columns: []string{
			"id", "meta", "name", "endpoint", "category", "protocol_version", "capabilities", "server_info", "instructions", "status", "last_refresh", "created", "modified",
		},
		New:             func() Model { return &Integration{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryMCPPrompts returns the registry entry for the mcp_prompts table.
func entryMCPPrompts() Entry {
	return Entry{
		Table: "mcp_prompts_v1",
		Columns: []string{
			"id", "integration_id", "meta", "name", "title", "description", "arguments", "created", "modified",
		},
		New:             func() Model { return &MCPPrompt{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryMCPResources returns the registry entry for the mcp_resources table.
func entryMCPResources() Entry {
	return Entry{
		Table: "mcp_resources_v1",
		Columns: []string{
			"id", "integration_id", "meta", "description", "mime_type", "name", "size", "title", "uri", "annotations", "created", "modified",
		},
		New:             func() Model { return &MCPResource{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryMCPTools returns the registry entry for the mcp_tools table.
func entryMCPTools() Entry {
	return Entry{
		Table: "mcp_tools_v1",
		Columns: []string{
			"id", "integration_id", "meta", "description", "name", "title", "input_schema", "output_schema", "annotations", "created", "modified",
		},
		New:             func() Model { return &MCPTool{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryComments returns the registry entry for the comments table.
func entryComments() Entry {
	return Entry{
		Table: "comments_v1",
		Columns: []string{
			"id", "object_id", "object_type", "user_id", "content", "reply_to", "created", "modified",
		},
		New: func() Model { return &Comment{} },
		Scan: func(m Model, s Scanner) error {
			c := m.(*Comment)
			return s.Scan(
				&c.ID,
				&c.ObjectID,
				&c.ObjectType,
				&c.UserID,
				&c.Content,
				&c.ReplyTo,
				&c.Created,
				&c.Modified,
			)
		},
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryMedia returns the registry entry for the media table.
func entryMedia() Entry {
	return Entry{
		Table: "media_v1",
		Columns: []string{
			"id", "name", "description", "uri", "content_type", "file_size", "checksum", "created_by", "converted_from", "created", "modified",
		},
		New:             func() Model { return &Media{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entryNotifications returns the registry entry for the notifications table.
func entryNotifications() Entry {
	return Entry{
		Table: "notifications_v1",
		Columns: []string{
			"id", "sender_id", "recipient_id", "type", "title", "message", "is_read", "reference", "reference_id", "created", "modified",
		},
		New:             func() Model { return &Notification{} },
		Scan:            defaultScan,
		OrderBy:         "id",
		ConflictColumns: []string{"id"},
	}
}

// entrySecrets returns the registry entry for the coffer_secrets table.
func entrySecrets() Entry {
	return Entry{
		Table: "coffer_secrets_v1",
		Columns: []string{
			"namespace", "id", "ciphertext", "key_id", "created", "modified",
		},
		New:             func() Model { return &CofferSecret{} },
		Scan:            defaultScan,
		OrderBy:         "namespace, id",
		ConflictColumns: []string{"namespace", "id"},
	}
}

// entryKeys returns the registry entry for the coffer_keys table.
func entryKeys() Entry {
	return Entry{
		Table: "coffer_keys_v1",
		Columns: []string{
			"key_id", "namespace", "locker", "shibboleth", "retired", "created",
		},
		New:             func() Model { return &CofferKey{} },
		Scan:            defaultScan,
		OrderBy:         "key_id",
		ConflictColumns: []string{"key_id"},
	}
}
