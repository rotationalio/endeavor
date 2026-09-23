package store

// Implements store and transaction operations for the TestCase model.

import (
	"context"
	"database/sql"

	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/model"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
)

var (
	listTestCasesForAgentSQL = fmt.Sprintf(
		`SELECT %s FROM task_test_cases ttc
			JOIN tasks t on ttc.task_id=t.id
			JOIN test_cases tc on ttc.test_case_id=tc.id`,
		store.FieldList("tc", crud.TestCases.Fields(model.List)))

	// Note: This returns only the latest test case version for each test case.
	listTestCasesForTaskSQL = fmt.Sprintf(
		`SELECT %s FROM task_test_cases ttc
        JOIN test_cases tc on ttc.test_case_id=tc.id
        JOIN test_case_versions tcv on tcv.test_case_id=tc.id
            AND tcv.version = (
                SELECT MAX(version) 
                FROM test_case_versions 
                WHERE test_case_id = tc.id
            )`,
		store.FieldList("tc", crud.TestCases.Fields(model.List)))

	listTestCasesForExperimentSQL = fmt.Sprintf(
		`SELECT %s FROM experiment_test_cases etc
			JOIN test_case_versions tcv ON etc.test_case_version_id=tcv.id
			JOIN test_cases tc ON tcv.test_case_id=tc.id`,
		store.FieldList("tc", crud.TestCases.Fields(model.List)))
)

//===========================================================================
// Txn Methods Including Test Case Associations
//===========================================================================

func (tx *Txn) ListTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.ListTestCases(filter)
	}
	return crud.TestCases.List(tx.Tx, filter)
}

func (tx *Txn) ListTestCasesForAgent(idOrSlug sql.NamedArg, query *filter.Filter) (cursor tidal.Cursor[*models.TestCase], err error) {
	if b, ok := tx.Tx.(AgentTestCaseStore); ok {
		return b.ListTestCasesForAgent(idOrSlug, query)
	}

	// Get the agent ID and check if it exists.
	var agentID ulid.ULID
	if agentID, err = tx.AgentExists(idOrSlug.Value); err != nil {
		return nil, err
	}

	// Filter the query by the agent ID.
	// TODO: note that any filtering or ordering will be incorrect because it needs
	// to be prefixed by "tc." - the table alias for the test cases table.
	query = query.And("t.agent_id", filter.Eq, agentID)

	// Execute the test case query joining on the task table and filtering by the agent ID.
	var rows *sql.Rows
	if rows, err = tx.Query(listTestCasesForAgentSQL+" "+query.Clause(), query.Params()...); err != nil {
		return nil, err
	}

	return store.Rows[*models.TestCase](tx.Tx, rows), nil
}

func (tx *Txn) ListTestCasesForTask(idOrSlug sql.NamedArg, query *filter.Filter, contextType media.Type, inputModality modality.Modality) (cursor tidal.Cursor[*models.TestCase], err error) {
	if b, ok := tx.Tx.(TaskTestCaseStore); ok {
		return b.ListTestCasesForTask(idOrSlug, query)
	}

	// Get the task ID and check if it exists.
	var taskID ulid.ULID
	if taskID, err = tx.TaskExists(idOrSlug.Value); err != nil {
		return nil, err
	}

	// Filter the query by the task ID.
	query = query.And("ttc.task_id", filter.Eq, taskID)

	// Filter by context type if provided
	if !contextType.IsUnknown() {
		query = query.And("tcv.context_type", filter.Eq, contextType.String())
	}

	// Filter by modality if provided
	if !inputModality.IsZero() {
		query = query.And("tcv.input_modality", filter.Eq, inputModality)
	}

	// Execute the test case query joining the associated task test cases table.
	var rows *sql.Rows
	if rows, err = tx.Query(listTestCasesForTaskSQL+" "+query.Clause(), query.Params()...); err != nil {
		return nil, err
	}

	return store.Rows[*models.TestCase](tx.Tx, rows), nil
}

func (tx *Txn) ListTestCasesForExperiment(idOrSlug sql.NamedArg, query *filter.Filter) (cursor tidal.Cursor[*models.TestCase], err error) {
	if b, ok := tx.Tx.(ExperimentTestCaseStore); ok {
		return b.ListTestCasesForExperiment(idOrSlug, query)
	}

	// Get the experiment ID and check if it exists.
	var experimentID ulid.ULID
	if experimentID, err = tx.ExperimentExists(idOrSlug.Value); err != nil {
		return nil, err
	}

	// Filter the query by the experiment ID.
	query = query.And("etc.experiment_id", filter.Eq, experimentID)

	// Execute the test case query joining the associated experiment test cases table.
	var rows *sql.Rows
	if rows, err = tx.Query(listTestCasesForExperimentSQL+" "+query.Clause(), query.Params()...); err != nil {
		return nil, err
	}

	return store.Rows[*models.TestCase](tx.Tx, rows), nil
}

func (tx *Txn) CreateTestCase(testCase *models.TestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.CreateTestCase(testCase)
	}
	return crud.TestCases.Create(tx.Tx, testCase)
}

func (tx *Txn) RetrieveTestCase(id ulid.ULID) (out *models.TestCase, err error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.RetrieveTestCase(id)
	}

	// Retrieve the test case.
	if out, err = crud.TestCases.Retrieve(tx.Tx, sql.Named("id", id)); err != nil {
		return nil, err
	}

	// Attach the test case versions list summary
	var cursor tidal.Cursor[*models.TestCaseVersion]
	if cursor, err = tx.ListTestCaseVersions(tidal.Where("test_case_id", filter.Eq, id)); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	out.Versions, err = cursor.List()
	if err != nil {
		return nil, err
	}

	// Attach the latest test case version
	// NOTE: this should not error if the test case has no versions.
	if out.Latest, err = tx.RetrieveLatestTestCaseVersion(id); err != nil {
		if !errors.Is(err, tidal.ErrNotFound) {
			return nil, err
		}
		out.Latest = nil
	}

	return out, nil
}

func (tx *Txn) UpdateTestCase(testCase *models.TestCase) error {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.UpdateTestCase(testCase)
	}
	return crud.TestCases.Update(tx.Tx, testCase)
}

func (tx *Txn) DeleteTestCase(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.DeleteTestCase(id)
	}
	return crud.TestCases.Delete(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) CreateCompassTestCase(taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) (err error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.CreateCompassTestCase(taskID, testCase, testCaseVersion)
	}

	if _, err = tx.CreateTestCase(testCase); err != nil {
		return err
	}

	// Associate the test case version with the test case.
	testCaseVersion.TestCaseID = testCase.ID
	if _, err = tx.CreateTestCaseVersion(testCaseVersion); err != nil {
		return err
	}

	// TODO: Handle attachments on the version.

	// Handle associations
	if !taskID.IsZero() {
		if _, err = tx.CreateTaskTestCase(&models.TaskTestCase{
			TaskID:     taskID,
			TestCaseID: testCase.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// PopulateTestCaseVersions attaches complete version records to each test case,
// sorted in descending order by the created timestamp.
func (tx *Txn) PopulateTestCaseVersions(testCases []*models.TestCase) (err error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.PopulateTestCaseVersions(testCases)
	}

	if len(testCases) == 0 {
		return nil
	}

	for _, tc := range testCases {
		if tc == nil {
			continue
		}

		var cursor tidal.Cursor[*models.TestCaseVersion]
		if cursor, err = tx.ListTestCaseVersions(filter.Where("test_case_id", filter.Eq, tc.ID).OrderBy("-created")); err != nil {
			return err
		}

		var summaries []*models.TestCaseVersion
		if summaries, err = cursor.List(); err != nil {
			cursor.CloseRows()
			return err
		}
		cursor.CloseRows()

		tc.Versions = make([]*models.TestCaseVersion, 0, len(summaries))
		for _, summary := range summaries {
			if summary == nil {
				continue
			}
			var full *models.TestCaseVersion
			if full, err = tx.RetrieveTestCaseVersion(summary.ID); err != nil {
				return err
			}
			tc.Versions = append(tc.Versions, full)
		}
	}
	return nil
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, filter filter.ListFilter) (out []*models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, terr = tx.ListTestCases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) ListTestCasesForAgent(ctx context.Context, idOrSlug sql.NamedArg, filter *filter.Filter) (out []*models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, terr = tx.ListTestCasesForAgent(idOrSlug, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) ListTestCasesForTask(ctx context.Context, idOrSlug sql.NamedArg, filter *filter.Filter, contextType media.Type, inputModality modality.Modality) (out []*models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, terr = tx.ListTestCasesForTask(idOrSlug, filter, contextType, inputModality); terr != nil {
			return terr
		}
		defer cursor.CloseRows()

		if out, terr = cursor.List(); terr != nil {
			return terr
		}

		// Retrieve the latest test case version for each test case.
		for _, testCase := range out {
			if testCase.Latest, terr = tx.RetrieveLatestTestCaseVersion(testCase.ID); terr != nil {
				return terr
			}
		}
		return terr
	})
	return out, err
}

func (s *Store) ListTestCasesForExperiment(ctx context.Context, idOrSlug sql.NamedArg, filter *filter.Filter) (out []*models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, terr = tx.ListTestCasesForExperiment(idOrSlug, filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTestCase(testCase)
		return err
	})
}

func (s *Store) RetrieveTestCase(ctx context.Context, id ulid.ULID) (testCase *models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		testCase, terr = tx.RetrieveTestCase(id)
		return terr
	})
	return testCase, err
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTestCase(testCase)
	})
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTestCase(id)
		return err
	})
}

func (s *Store) CreateCompassTestCase(ctx context.Context, taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.CreateCompassTestCase(taskID, testCase, testCaseVersion)
	})
}

func (s *Store) PopulateTestCaseVersions(ctx context.Context, testCases []*models.TestCase) error {
	return s.WithReadOnly(ctx, func(tx *Txn) error {
		return tx.PopulateTestCaseVersions(testCases)
	})
}
