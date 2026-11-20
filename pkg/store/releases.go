package store

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/model"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Retrieves deployed (and non-retired) releases.
const deployedReleasesSQL = `
	SELECT r.* FROM releases r
	WHERE r.environment_id=:environment_id
	  AND r.task_id=:task_id
	  AND r.deployed_on IS NOT NULL
	  AND r.retired_on IS NULL
`

// Copies experiment integrations to the release integrations table. Integrations
// are determined by UNIONing the integration IDs from any MCP capability that
// is associated with the experiment.
const copyExperimentIntegrationsSQL = `INSERT INTO release_integrations (release_id, integration_id)
	SELECT :release_id, integration_id FROM (
		SELECT mp.integration_id
		FROM experiment_prompts ep
		JOIN mcp_prompts mp ON mp.id = ep.prompt_id
		WHERE ep.experiment_id = :experiment_id
		UNION
		SELECT mr.integration_id
		FROM experiment_resources er
		JOIN mcp_resources mr ON mr.id = er.resource_id
		WHERE er.experiment_id = :experiment_id
		UNION
		SELECT mt.integration_id
		FROM experiment_tools et
		JOIN mcp_tools mt ON mt.id = et.tool_id
		WHERE et.experiment_id = :experiment_id
	) integrations`

// Copies experiment capabilities to a new release.
const (
	copyExperimentPromptsSQL = `INSERT INTO release_prompts (release_id, prompt_id)
		SELECT :release_id, prompt_id FROM experiment_prompts WHERE experiment_id=:experiment_id`
	copyExperimentResourcesSQL = `INSERT INTO release_resources (release_id, resource_id)
		SELECT :release_id, resource_id FROM experiment_resources WHERE experiment_id=:experiment_id`
	copyExperimentToolsSQL = `INSERT INTO release_tools (release_id, tool_id)
		SELECT :release_id, tool_id FROM experiment_tools WHERE experiment_id=:experiment_id`
)

// Copies release integrations and capabilities to a new release.
const (
	copyReleaseIntegrationsSQL = `INSERT INTO release_integrations (release_id, integration_id)
	SELECT :new_release_id, integration_id
	FROM release_integrations
	WHERE release_id = :source_release_id`
	copyReleasePromptsSQL = `INSERT INTO release_prompts (release_id, prompt_id)
		SELECT :new_release_id, prompt_id FROM release_prompts WHERE release_id=:source_release_id`
	copyReleaseResourcesSQL = `INSERT INTO release_resources (release_id, resource_id)
		SELECT :new_release_id, resource_id FROM release_resources WHERE release_id=:source_release_id`
	copyReleaseToolsSQL = `INSERT INTO release_tools (release_id, tool_id)
		SELECT :new_release_id, tool_id FROM release_tools WHERE release_id=:source_release_id`
)

//=============================================================================
// Transaction Release Operations
//=============================================================================

// CreateRelease promotes a Release from its Experiment and
// snapshots the Experiment's prompts, resources, tools, and derived
// integrations.
func (tx *Txn) CreateRelease(release *models.Release) error {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.CreateRelease(release)
	}

	if !release.ExperimentID.Valid {
		return errors.ErrMissingExperiment
	}

	var err error
	if _, err = crud.Releases.Create(tx.Tx, release); err != nil {
		return fmt.Errorf("create release: %w", err)
	}

	for _, query := range []string{copyExperimentPromptsSQL, copyExperimentResourcesSQL, copyExperimentToolsSQL} {
		if _, err = tx.Exec(query,
			sql.Named("release_id", release.ID),
			sql.Named("experiment_id", release.ExperimentID.ULID),
		); err != nil {
			return fmt.Errorf("copy experiment capabilities: %w", err)
		}
	}

	if _, err = tx.Exec(copyExperimentIntegrationsSQL,
		sql.Named("release_id", release.ID),
		sql.Named("experiment_id", release.ExperimentID.ULID),
	); err != nil {
		return fmt.Errorf("copy experiment integrations: %w", err)
	}

	return tx.VerifyAndUpdateTaskState(release.TaskID)
}

// LatestRelease returns the highest semantic-versioned Release for the task
// and environment that is deployed and not retired.
func (tx *Txn) LatestRelease(taskULIDorSlug any, environmentID ulid.ULID) (*models.Release, error) {
	var (
		err    error
		arg    sql.NamedArg
		taskID ulid.ULID
		rows   *sql.Rows
		latest *models.Release
	)

	if arg, err = argumentFromID(taskULIDorSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.LatestRelease(arg, environmentID)
	}

	if taskID, err = tx.TaskExists(arg); err != nil {
		return nil, err
	}

	if rows, err = tx.Query(deployedReleasesSQL,
		sql.Named("task_id", taskID),
		sql.Named("environment_id", environmentID),
	); err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		release := &models.Release{}
		if err = release.Scan(tidal.Retrieve, rows); err != nil {
			return nil, err
		}

		if latest == nil || release.Version.Compare(latest.Version) > 0 {
			latest = release
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if latest == nil {
		return nil, tidal.ErrNotFound
	}
	return latest, nil
}

var listModelReleasesSQL = fmt.Sprintf(
	`SELECT %s FROM releases r JOIN environments e ON e.id = r.environment_id JOIN experiments exp ON exp.id = r.experiment_id`,
	store.FieldList("r", crud.Releases.Fields(model.List)))

func (tx *Txn) ListModelReleases(modelID ulid.ULID, query *filter.Filter) (_ tidal.Cursor[*models.Release], err error) {
	query = query.And("exp.model_id", filter.Eq, modelID)
	query = query.OrderBy("r.created")

	var rows *sql.Rows
	if rows, err = tx.Query(listModelReleasesSQL+" "+query.Clause(), query.Params()...); err != nil {
		return nil, err
	}

	return store.Rows[*models.Release](tx.Tx, rows), nil
}

// CloneRelease creates a new Release in the destination environment identified
// by environmentID. It copies the source Release metadata and immutable
// capability and integration snapshots, while resetting the new Release's ID,
// provider, usage, deployed, and retired state.
func (tx *Txn) CloneRelease(source *models.Release, environmentID ulid.ULID) (_ *models.Release, err error) {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.CloneRelease(source, environmentID)
	}

	clone := source.Clone(environmentID)
	if _, err = crud.Releases.Create(tx.Tx, clone); err != nil {
		return nil, err
	}

	for _, query := range []string{copyReleasePromptsSQL, copyReleaseResourcesSQL, copyReleaseToolsSQL} {
		if _, err = tx.Exec(query,
			sql.Named("new_release_id", clone.ID),
			sql.Named("source_release_id", source.ID),
		); err != nil {
			return nil, err
		}
	}

	if _, err = tx.Exec(copyReleaseIntegrationsSQL,
		sql.Named("new_release_id", clone.ID),
		sql.Named("source_release_id", source.ID),
	); err != nil {
		return nil, err
	}

	return clone, nil
}

//=============================================================================
// Store Release Operations
//=============================================================================

// LatestRelease returns the highest semantic-versioned Release for the task
// and environment that is deployed and not retired.
func (s *Store) LatestRelease(ctx context.Context, taskID any, environmentID ulid.ULID) (*models.Release, error) {
	var out *models.Release
	err := s.WithReadOnly(ctx, func(tx *Txn) error {
		var err error
		out, err = tx.LatestRelease(taskID, environmentID)
		return err
	})
	return out, err
}

// CloneRelease creates a new Release in the destination environment identified
// by environmentID. It copies the source Release metadata and immutable
// capability and integration snapshots, while resetting the new Release's ID,
// provider, usage, deployed, and retired state.
func (s *Store) CloneRelease(ctx context.Context, source *models.Release, environmentID ulid.ULID) (*models.Release, error) {
	var out *models.Release
	err := s.WithTx(ctx, nil, func(tx *Txn) error {
		var err error
		out, err = tx.CloneRelease(source, environmentID)
		return err
	})
	return out, err
}

// CreateRelease promotes a Release from its Experiment and
// snapshots the Experiment's prompts, resources, tools, and derived
// integrations.
func (s *Store) CreateRelease(ctx context.Context, release *models.Release) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.CreateRelease(release)
	})
}

func (s *Store) ListModelReleases(ctx context.Context, modelID ulid.ULID, filter *filter.Filter) (out []*models.Release, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) error {
		var cursor tidal.Cursor[*models.Release]
		if cursor, err = tx.ListModelReleases(modelID, filter); err != nil {
			return err
		}
		defer cursor.CloseRows()
		out, err = cursor.List()
		return err
	})
	return out, err
}

//=============================================================================
// Release CRUD Operations
//=============================================================================

// ListReleases lists Releases matching the supplied filter within the transaction.
func (tx *Txn) ListReleases(filter filter.ListFilter) (tidal.Cursor[*models.Release], error) {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.ListReleases(filter)
	}
	return crud.Releases.List(tx.Tx, filter)
}

// ListReleasesForTask lists Releases associated with a task ID or slug.
func (tx *Txn) ListReleasesForTask(taskIDorSlug any, filter *filter.Filter) (_ tidal.Cursor[*models.Release], err error) {
	var (
		arg    sql.NamedArg
		taskID ulid.ULID
	)

	if b, ok := tx.Tx.(ReleaseStore); ok {
		if arg, err = argumentFromID(taskIDorSlug); err != nil {
			return nil, err
		}
		return b.ListReleasesForTask(arg, filter)
	}
	if arg, err = argumentFromID(taskIDorSlug); err != nil {
		return nil, err
	}

	if taskID, err = tx.TaskExists(arg); err != nil {
		return nil, err
	}

	return crud.Releases.List(tx.Tx, filter.And("task_id", tidal.Eq, taskID))
}

// NextTaskReleaseVersion returns the next unused minor version for the task.
// It uses the highest semantic version among all of the task's releases,
// including retired ones, then increments the minor (e.g. 1.0.0 -> 1.1.0).
// When the task has no releases, it returns 1.0.0.
func (tx *Txn) NextTaskReleaseVersion(taskIDorSlug any) (semver.Version, error) {
	cursor, err := tx.ListReleasesForTask(taskIDorSlug, &filter.Filter{})
	if err != nil {
		return semver.Version{}, err
	}
	defer cursor.CloseRows()

	releases, err := cursor.List()
	if err != nil {
		return semver.Version{}, err
	}

	next := semver.Version{Major: 1}
	if len(releases) == 0 {
		return next, nil
	}

	var latest semver.Version
	for i, release := range releases {
		if i == 0 || release.Version.Compare(latest) > 0 {
			latest = release.Version
		}
	}
	latest.Minor++
	latest.Patch = 0
	latest.PreRelease = ""
	latest.BuildMeta = ""
	return latest, nil
}

// ExperimentDeployState reports whether the experiment is live and which
// release to retire or re-deploy. A zero LiveReleaseID and RedeployReleaseID
// means the experiment has never been deployed.
func (tx *Txn) ExperimentDeployState(experimentID ulid.ULID) (models.ExperimentDeployState, error) {
	var state models.ExperimentDeployState
	if experimentID.IsZero() {
		return state, nil
	}

	cursor, err := tx.ListReleases(filter.Where("experiment_id", filter.Eq, experimentID))
	if err != nil {
		return state, err
	}
	defer cursor.CloseRows()

	releases, err := cursor.List()
	if err != nil {
		return state, err
	}

	var latestLive, latestRetired *models.Release
	for _, release := range releases {
		if release.IsDeployed() {
			if latestLive == nil || releaseTimestampIsNewer(release.DeployedOn, latestLive.DeployedOn, release, latestLive) {
				latestLive = release
			}
			continue
		}
		if !release.IsRetired() {
			continue
		}
		if latestRetired == nil || releaseTimestampIsNewer(release.RetiredOn, latestRetired.RetiredOn, release, latestRetired) {
			latestRetired = release
		}
	}

	if latestLive != nil {
		state.Live = true
		state.LiveReleaseID = latestLive.ID
		return state, nil
	}
	if latestRetired != nil {
		state.RedeployReleaseID = latestRetired.ID
	}
	return state, nil
}

func releaseTimestampIsNewer(candidateAt, currentAt sql.NullTime, candidate, current *models.Release) bool {
	if candidateAt.Time.After(currentAt.Time) {
		return true
	}
	if candidateAt.Time.Before(currentAt.Time) {
		return false
	}
	if c := candidate.Created.Compare(current.Created); c != 0 {
		return c > 0
	}
	return candidate.Version.Compare(current.Version) > 0
}

// RetrieveRelease retrieves a Release by ID within the transaction.
func (tx *Txn) RetrieveRelease(id ulid.ULID) (release *models.Release, err error) {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		if release, err = b.RetrieveRelease(id); err != nil {
			return nil, err
		}
	} else {
		if release, err = crud.Releases.Retrieve(tx.Tx, sql.Named("id", id)); err != nil {
			return nil, err
		}
	}
	if release == nil {
		return nil, tidal.ErrNotFound
	}

	// Load associations if they were not loaded already

	if release.Task == nil {
		if release.Task, err = tx.RetrieveTask(release.TaskID); err != nil {
			return nil, err
		}
	}

	if release.Environment == nil {
		if release.Environment, err = tx.RetrieveEnvironment(release.EnvironmentID); err != nil {
			return nil, err
		}
	}

	if release.Experiment == nil && release.ExperimentID.Valid {
		if release.Experiment, err = tx.RetrieveExperiment(release.ExperimentID.ULID); err != nil {
			return nil, err
		}
	}

	if release.Usage == nil && release.UsageID.Valid {
		if release.Usage, err = tx.RetrieveUsage(release.UsageID.ULID); err != nil {
			return nil, err
		}
	}

	return release, nil
}

// UpdateRelease updates a Release within the transaction.
func (tx *Txn) UpdateRelease(release *models.Release) error {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.UpdateRelease(release)
	}
	if err := crud.Releases.Update(tx.Tx, release); err != nil {
		return err
	}
	return tx.VerifyAndUpdateTaskState(release.TaskID)
}

// DeleteRelease deletes a Release by ID within the transaction.
func (tx *Txn) DeleteRelease(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ReleaseStore); ok {
		return b.DeleteRelease(id)
	}

	release, err := tx.RetrieveRelease(id)
	if err != nil {
		return nil, err
	}

	result, err := crud.Releases.Delete(tx.Tx, sql.Named("id", id))
	if err != nil {
		return result, err
	}
	if err = tx.VerifyAndUpdateTaskState(release.TaskID); err != nil {
		return result, err
	}
	return result, nil
}

//=============================================================================
// Store Methods
//=============================================================================

// ListReleases lists Releases matching the supplied filter.
func (s *Store) ListReleases(ctx context.Context, filter filter.ListFilter) (out []*models.Release, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Release]
		if cursor, terr = tx.ListReleases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

// ListReleasesForTask lists Releases associated with a task ID or slug.
func (s *Store) ListReleasesForTask(ctx context.Context, taskIDorSlug any, filter *filter.Filter) (out []*models.Release, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Release]
		if cursor, terr = tx.ListReleasesForTask(taskIDorSlug, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

// RetrieveRelease retrieves a Release by ID.
func (s *Store) RetrieveRelease(ctx context.Context, id ulid.ULID) (release *models.Release, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		release, terr = tx.RetrieveRelease(id)
		return terr
	})
	return release, err
}

// UpdateRelease updates a Release.
func (s *Store) UpdateRelease(ctx context.Context, release *models.Release) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateRelease(release)
	})
}

// DeleteRelease deletes a Release by ID.
func (s *Store) DeleteRelease(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) (err error) {
		_, err = tx.DeleteRelease(id)
		return err
	})
}
