// Package testdata holds row IDs from suite/testdata/*/*.sql scenario fixtures
// (everything except base_refs.sql; see suite/base_refs_ids.go for those).
package testdata

import "go.rtnl.ai/ulid"

// create_updates_task_state.sql
var (
	TaskMetricCreateHookID         ulid.ULID
	TaskExperimentCreateHookID     ulid.ULID
	TestCaseMetricCreateHookID     ulid.ULID
	TestCaseExperimentCreateHookID ulid.ULID
	ExperimentMetricCreateHookID   ulid.ULID
	MetricExperimentCreateHookID   ulid.ULID
)

// verify_task_state.sql
var (
	VerifyEmptyTaskID               ulid.ULID
	VerifyCompleteDraftTaskID       ulid.ULID
	VerifyExperimentingTaskID       ulid.ULID
	VerifyDeployedTaskID            ulid.ULID
	VerifyCompleteDraftExperimentID ulid.ULID
	VerifyExperimentingExperimentID ulid.ULID
	VerifyDeployedExperimentID      ulid.ULID
	VerifyCompleteDraftMetricID     ulid.ULID
	VerifyDeployedMetricID          ulid.ULID
	VerifyCompleteDraftTestCaseID   ulid.ULID
	VerifyExperimentingTestCaseID   ulid.ULID
	VerifyDeployedTestCaseID        ulid.ULID
)

// list_metrics_by_task.sql
var (
	ListFilterMetricID      ulid.ULID
	ListFilterOtherTaskID   ulid.ULID
	ListFilterOtherMetricID ulid.ULID
)

// list_mcpresources_by_mime_type.sql
var (
	ListFilterPlainResourceID ulid.ULID
	ListFilterJSONResourceID  ulid.ULID
)

// list_mcpprompts_by_integration.sql
var (
	ListFilterOtherIntegrationID ulid.ULID
	ListFilterPromptID           ulid.ULID
	ListFilterOtherPromptID      ulid.ULID
)

// list_integrations_by_status.sql
var (
	ListFilterConnectedIntegrationID ulid.ULID
	ListFilterPendingIntegrationID   ulid.ULID
)

// list_media_filters.sql
var (
	ListFilterPDFMediaID     ulid.ULID
	ListFilterPNGMediaID     ulid.ULID
	ListFilterUserPNGMediaID ulid.ULID
)

// list_comments_by_object.sql
var (
	ListFilterCommentID      ulid.ULID
	ListFilterDecoyCommentID ulid.ULID
)

// list_notifications_by_recipient.sql
var (
	ListFilterUnreadNotificationID ulid.ULID
	ListFilterReadNotificationID   ulid.ULID
	ListFilterDecoyNotificationID  ulid.ULID
)

// coffer_key_retire_blocked.sql
var (
	CofferKeyRetireBlockedKeyID ulid.ULID
	CofferSecretRetireBlockedID ulid.ULID
)

// coffer_secret_count.sql
var (
	CofferSecretCountID ulid.ULID
)

// coffer_secret_cas.sql
var (
	CofferSecretCASID ulid.ULID
)

// schema_delete_restricted.sql
var (
	SchemaDeleteRestrictedID           ulid.ULID
	SchemaDeleteRestrictedExperimentID ulid.ULID
)

// mcptool_schema_delete_restricted.sql
var (
	MCPToolSchemaDeleteRestrictedSchemaID ulid.ULID
	MCPToolSchemaDeleteRestrictedToolID   ulid.ULID
)

// test_case_cascade_versions.sql
var (
	TestCaseCascadeID        ulid.ULID
	TestCaseVersionCascadeID ulid.ULID
)

// generation_cascade_scores.sql
var (
	GenerationCascadeID ulid.ULID
)

// task_version_delete_restricted.sql
var (
	TaskVersionDeleteRestrictedGenerationID ulid.ULID
)

func init() {
	// create_updates_task_state.sql
	TaskMetricCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000019")
	TaskExperimentCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000024")
	TestCaseMetricCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000038")
	TestCaseExperimentCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000039")
	ExperimentMetricCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000035")
	MetricExperimentCreateHookID, _ = ulid.UUID("00000000-0000-4000-8000-000000000036")

	// verify_task_state.sql
	VerifyEmptyTaskID, _ = ulid.UUID("00000000-0000-4000-8000-000000000028")
	VerifyCompleteDraftTaskID, _ = ulid.UUID("00000000-0000-4000-8000-000000000029")
	VerifyExperimentingTaskID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002a")
	VerifyDeployedTaskID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002b")
	VerifyCompleteDraftExperimentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002c")
	VerifyExperimentingExperimentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002d")
	VerifyDeployedExperimentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002e")
	VerifyCompleteDraftMetricID, _ = ulid.UUID("00000000-0000-4000-8000-00000000002f")
	VerifyDeployedMetricID, _ = ulid.UUID("00000000-0000-4000-8000-000000000031")
	VerifyCompleteDraftTestCaseID, _ = ulid.UUID("00000000-0000-4000-8000-000000000032")
	VerifyExperimentingTestCaseID, _ = ulid.UUID("00000000-0000-4000-8000-000000000033")
	VerifyDeployedTestCaseID, _ = ulid.UUID("00000000-0000-4000-8000-000000000034")

	// list_metrics_by_task.sql
	ListFilterMetricID, _ = ulid.UUID("00000000-0000-4000-8000-000000000040")
	ListFilterOtherTaskID, _ = ulid.UUID("00000000-0000-4000-8000-000000000041")
	ListFilterOtherMetricID, _ = ulid.UUID("00000000-0000-4000-8000-000000000042")

	// list_mcpresources_by_mime_type.sql
	ListFilterPlainResourceID, _ = ulid.UUID("00000000-0000-4000-8000-000000000046")
	ListFilterJSONResourceID, _ = ulid.UUID("00000000-0000-4000-8000-000000000047")

	// list_mcpprompts_by_integration.sql
	ListFilterOtherIntegrationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000044")
	ListFilterPromptID, _ = ulid.UUID("00000000-0000-4000-8000-000000000043")
	ListFilterOtherPromptID, _ = ulid.UUID("00000000-0000-4000-8000-000000000045")

	// list_integrations_by_status.sql
	ListFilterConnectedIntegrationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000048")
	ListFilterPendingIntegrationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000049")

	// list_media_filters.sql
	ListFilterPDFMediaID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004a")
	ListFilterPNGMediaID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004b")
	ListFilterUserPNGMediaID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004c")

	// list_comments_by_object.sql
	ListFilterCommentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004d")
	ListFilterDecoyCommentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004e")

	// list_notifications_by_recipient.sql
	ListFilterUnreadNotificationID, _ = ulid.UUID("00000000-0000-4000-8000-00000000004f")
	ListFilterReadNotificationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000050")
	ListFilterDecoyNotificationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000051")

	// coffer_key_retire_blocked.sql
	CofferKeyRetireBlockedKeyID, _ = ulid.UUID("00000000-0000-4000-8000-000000000050")
	CofferSecretRetireBlockedID, _ = ulid.UUID("00000000-0000-4000-8000-000000000051")

	// coffer_secret_count.sql
	CofferSecretCountID, _ = ulid.UUID("00000000-0000-4000-8000-000000000052")

	// coffer_secret_cas.sql
	CofferSecretCASID, _ = ulid.UUID("00000000-0000-4000-8000-000000000053")

	// schema_delete_restricted.sql
	SchemaDeleteRestrictedID, _ = ulid.UUID("00000000-0000-4000-8000-000000000054")
	SchemaDeleteRestrictedExperimentID, _ = ulid.UUID("00000000-0000-4000-8000-000000000055")

	// mcptool_schema_delete_restricted.sql
	MCPToolSchemaDeleteRestrictedSchemaID, _ = ulid.UUID("00000000-0000-4000-8000-000000000056")
	MCPToolSchemaDeleteRestrictedToolID, _ = ulid.UUID("00000000-0000-4000-8000-000000000057")

	// test_case_cascade_versions.sql
	TestCaseCascadeID, _ = ulid.UUID("00000000-0000-4000-8000-000000000058")
	TestCaseVersionCascadeID, _ = ulid.UUID("00000000-0000-4000-8000-000000000059")

	// generation_cascade_scores.sql
	GenerationCascadeID, _ = ulid.UUID("00000000-0000-4000-8000-00000000005a")

	// task_version_delete_restricted.sql
	TaskVersionDeleteRestrictedGenerationID, _ = ulid.UUID("00000000-0000-4000-8000-00000000005b")
}
