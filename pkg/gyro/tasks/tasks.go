// Package tasks handles versioned Horizon task snapshots stored by releases.
//
// # Adding a New Snapshot Version
//
// When adding a snapshot version, update [CurrentSnapshotVersion] and add an
// upgrader from the previous version. Then extend the switch in
// [upgradeSnapshotToCurrent] so each older version follows the upgrade chain.
//
// For example, adding version 3 would add a v2-to-v3 upgrader and update the
// dispatch function like this:
//
//	func upgradeV2ToV3(snapshot json.RawMessage) (json.RawMessage, error) {
//		// Convert the v2 payload to v3.
//	}
//
//	func upgradeSnapshotToCurrent(version string, snapshot json.RawMessage) (json.RawMessage, error) {
//		switch version {
//		case SnapshotVersionV1:
//			// Add the v2-to-v3 upgrade after upgrading v1 to v2.
//			v2, err := upgradeV1ToV2(snapshot)
//			if err != nil {
//				return nil, err
//			}
//			return upgradeV2ToV3(v2)
//		case SnapshotVersionV2:
//			// Upgrade the previously current version to v3.
//			return upgradeV2ToV3(snapshot)
//		case SnapshotVersionV3:
//			// V3 is now current, so no upgrade is necessary.
//			return snapshot, nil
//		default:
//			return nil, fmt.Errorf("unsupported task snapshot version %q", version)
//		}
//	}
package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"

	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const (
	// The current snapshot version used by Horizon tasks.
	CurrentSnapshotVersion = SnapshotVersionV2

	SnapshotVersionV1 = "1" // Legacy endeavor/pkg/horizon.Task
	SnapshotVersionV2 = "2" // Initial version of the Horizon library task.Task
)

// VersionedTaskSnapshot stores a task payload independently from its format version.
type VersionedTaskSnapshot struct {
	Version  string          `json:"version"`
	Snapshot json.RawMessage `json:"snapshot"`
}

// MarshalSnapshot serializes a task using the current snapshot format.
func MarshalSnapshot(tsk *task.Task) ([]byte, error) {
	if tsk == nil {
		return nil, fmt.Errorf("task snapshot is required")
	}

	snapshot, err := json.Marshal(tsk)
	if err != nil {
		return nil, fmt.Errorf("marshal Horizon task: %w", err)
	}

	return json.Marshal(VersionedTaskSnapshot{
		Version:  CurrentSnapshotVersion,
		Snapshot: snapshot,
	})
}

// DecodeSnapshot upgrades a stored snapshot to the current Horizon task format.
// Bare task JSON is treated as version 1 for compatibility with pre-migration data.
func DecodeSnapshot(data []byte) (*task.Task, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("task snapshot is empty")
	}

	var shape map[string]json.RawMessage
	if err := json.Unmarshal(data, &shape); err != nil {
		return nil, fmt.Errorf("decode task snapshot: %w", err)
	}

	var envelope VersionedTaskSnapshot
	if _, wrapped := shape["snapshot"]; wrapped {
		// Not a bare task JSON; treat as a versioned envelope.
		if err := json.Unmarshal(data, &envelope); err != nil {
			return nil, fmt.Errorf("decode task snapshot envelope: %w", err)
		}
	} else {
		// Is a bare task JSON; treat as version 1.
		envelope.Version = SnapshotVersionV1
		envelope.Snapshot = append(json.RawMessage(nil), data...)
	}
	if len(envelope.Snapshot) == 0 || bytes.Equal(bytes.TrimSpace(envelope.Snapshot), []byte("null")) {
		return nil, fmt.Errorf("task snapshot version %q has no snapshot payload", envelope.Version)
	}

	// Upgrade the snapshot to the current version. Technically, this will
	// break the immutability of the snapshot, but it's necessary to ensure
	// execution compatibility with older versions.
	snapshot, err := upgradeSnapshotToCurrent(envelope.Version, envelope.Snapshot)
	if err != nil {
		return nil, fmt.Errorf("upgrade task snapshot version %q: %w", envelope.Version, err)
	}

	var tsk task.Task
	if err := json.Unmarshal(snapshot, &tsk); err != nil {
		return nil, fmt.Errorf("decode Horizon task: %w", err)
	}

	if ids := legacyCapabilityIDs(tsk.Capabilities); len(ids) > 0 {
		rlog.WarnAttrs(context.Background(), "Horizon task snapshot contains legacy capability IDs",
			slog.Any("capability_ids", ids),
			slog.String("action", "delete and recreate the release to snapshot named capabilities"),
		)
		return nil, fmt.Errorf("horizon task snapshot contains capability IDs %v; release must be deleted and re-created to snapshot named capabilities", ids)
	}

	return &tsk, nil
}

// upgradeSnapshotToCurrent routes snapshots through the upgrade path for their
// recorded version. If it cannot be upgraded, an error is returned indicating
// the snapshot is incompatible with the current version and must be
// re-snapshotted (the release must be re-deployed at a new version or deleted
// and re-deployed).
func upgradeSnapshotToCurrent(version string, snapshot json.RawMessage) (json.RawMessage, error) {
	switch version {
	case SnapshotVersionV1:
		return upgradeV1ToV2(snapshot)
	case SnapshotVersionV2:
		return snapshot, nil
	default:
		return nil, fmt.Errorf("unsupported task snapshot version %q; release must be deleted and re-deployed or re-snapshotted", version)
	}
}

// upgradeV1ToV2 converts legacy prompt templates and capabilities to the
// Horizon library (go.rtnl.ai/horizon) format.
func upgradeV1ToV2(snapshot json.RawMessage) (json.RawMessage, error) {
	// Keep fields as raw JSON to preserve unrelated task and prompt fields.
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(snapshot, &fields); err != nil {
		return nil, err
	}

	// V1 stored prompt text in template fields; V2 reads content fields.
	if raw, ok := fields["prompts"]; ok {
		var prompts []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &prompts); err != nil {
			return nil, fmt.Errorf("decode legacy prompts: %w", err)
		}
		for _, prompt := range prompts {
			if template, ok := prompt["template"]; ok {
				// Prefer explicit current-format content, even when it is empty.
				if _, exists := prompt["content"]; !exists {
					prompt["content"] = template
				}
				delete(prompt, "template")
			}
		}
		// Replace only the prompt payload, retaining unrelated snapshot fields.
		var err error
		if fields["prompts"], err = json.Marshal(prompts); err != nil {
			return nil, fmt.Errorf("encode upgraded prompts: %w", err)
		}
	}

	// Missing or null capabilities need no conversion.
	capabilities, ok := fields["capabilities"]
	if !ok || bytes.Equal(bytes.TrimSpace(capabilities), []byte("null")) {
		return json.Marshal(fields) // Return modified JSON.
	}

	// Array-shaped capabilities are already compatible with V2. Return the
	// updated snapshot rather than discarding the prompt conversion.
	trimmed := bytes.TrimSpace(capabilities)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return json.Marshal(fields) // Return modified JSON.
	}

	// V1 stored capabilities either as a grouped object of string slices or as
	// a boolean name set; V2 represents both as a flat slice of names.
	var legacy map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &legacy); err != nil {
		return nil, fmt.Errorf("decode legacy capabilities object: %w", err)
	}
	if len(legacy) == 0 {
		fields["capabilities"] = json.RawMessage("[]")
		return json.Marshal(fields) // Return modified JSON.
	}

	// Legacy snapshots have used either grouped capability arrays (such as
	// tools/resources/prompts) or a boolean name set. Detect the grouped shape
	// before decoding so each is normalized to the current flat name slice.
	grouped := false
	for name, raw := range legacy {
		if isCapabilityGroup(name) && isJSONArray(raw) {
			grouped = true
			break
		}
	}

	names := make([]string, 0, len(legacy))
	if grouped {
		for name, raw := range legacy {
			if !isCapabilityGroup(name) {
				return nil, fmt.Errorf("legacy capabilities object has unsupported entry %q; release must be deleted and re-deployed or re-snapshotted", name)
			}
			var group []string
			if err := json.Unmarshal(raw, &group); err != nil {
				return nil, fmt.Errorf("decode legacy capability group %q: %w", name, err)
			}
			names = append(names, group...)
		}
	} else {
		// Boolean values make this object a lossless name set. Other object shapes
		// may contain capability data that cannot safely be inferred or discarded.
		for name, raw := range legacy {
			var enabled bool
			if err := json.Unmarshal(raw, &enabled); err != nil {
				return nil, fmt.Errorf("legacy capabilities object has unsupported entry %q; release must be deleted and re-deployed or re-snapshotted", name)
			}
			if enabled {
				names = append(names, name)
			}
		}
	}

	// Sort the names to ensure consistent ordering and return the sorted list.
	sort.Strings(names)
	fields["capabilities"], _ = json.Marshal(names)
	return json.Marshal(fields)
}

// legacyCapabilityIDs returns capability values that are ULIDs rather than names.
func legacyCapabilityIDs(names []capabilities.Name) []string {
	var ids []string
	for _, name := range names {
		if _, err := ulid.Parse(string(name)); err == nil {
			ids = append(ids, string(name))
		}
	}
	return ids
}

// Reports whether a legacy capability key names a supported group.
func isCapabilityGroup(name string) bool {
	switch name {
	case "tools", "resources", "prompts":
		return true
	default:
		return false
	}
}

// Checks whether a raw JSON value has an array at its top level.
func isJSONArray(value json.RawMessage) bool {
	trimmed := bytes.TrimSpace(value)
	return len(trimmed) > 0 && trimmed[0] == '['
}
