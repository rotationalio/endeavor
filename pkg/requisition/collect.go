package requisition

import (
	"context"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strings"

	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Request Filter
//=============================================================================

// TestCaseRequisition selects test cases to export into a bundle. Only one filter
// is allowed: agent, task, experiment, or test cases.
type TestCaseRequisition struct {
	Agent      string      `json:"agent,omitempty" form:"agent"`
	Task       string      `json:"task,omitempty" form:"task"`
	Experiment string      `json:"experiment,omitempty" form:"experiment"`
	TestCases  []ulid.ULID `json:"testcases,omitempty" form:"testcases"`
}

// ParseTestCaseRequisitionQuery parses download query parameters.
func ParseTestCaseRequisitionQuery(q url.Values) (TestCaseRequisition, error) {
	out := TestCaseRequisition{
		Agent:      q.Get("agent"),
		Task:       q.Get("task"),
		Experiment: q.Get("experiment"),
	}
	for _, raw := range q["testcases"] {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		id, err := ulid.Parse(raw)
		if err != nil {
			return TestCaseRequisition{}, fmt.Errorf("invalid testcases ULID %q: %w", raw, err)
		}
		out.TestCases = append(out.TestCases, id)
	}
	return out, nil
}

// Normalize trims filter fields.
func (r *TestCaseRequisition) Normalize() {
	if r == nil {
		return
	}
	r.Agent = strings.TrimSpace(r.Agent)
	r.Task = strings.TrimSpace(r.Task)
	r.Experiment = strings.TrimSpace(r.Experiment)
}

// Validate ensures exactly one filter is set.
func (r *TestCaseRequisition) Validate() error {
	if r == nil {
		return nil
	}

	r.Normalize()

	n := 0
	if r.Agent != "" {
		n++
	}
	if r.Task != "" {
		n++
	}
	if r.Experiment != "" {
		n++
	}
	if len(r.TestCases) > 0 {
		n++
	}
	if n != 1 {
		return errors.ValidationError(nil, errors.OneOfTooMany("agent", "task", "experiment", "testcases"))
	}

	if r.Agent != "" {
		if _, err := ulid.Parse(r.Agent); err != nil {
			if err := slugify.Validate(r.Agent); err != nil {
				return errors.ValidationError(nil, errors.IncorrectField("agent", "must be a valid ULID or slug"))
			}
		}
	}
	if r.Task != "" {
		if _, err := ulid.Parse(r.Task); err != nil {
			if err := slugify.Validate(r.Task); err != nil {
				return errors.ValidationError(nil, errors.IncorrectField("task", "must be a valid ULID or slug"))
			}
		}
	}
	if r.Experiment != "" {
		if _, err := ulid.Parse(r.Experiment); err != nil {
			if err := slugify.Validate(r.Experiment); err != nil {
				return errors.ValidationError(nil, errors.IncorrectField("experiment", "must be a valid ULID or slug"))
			}
		}
	}

	return nil
}

func (r *TestCaseRequisition) agentParam() (sql.NamedArg, bool) {
	return idOrSlugParam(r.Agent, "agent_")
}

func (r *TestCaseRequisition) taskParam() (sql.NamedArg, bool) {
	return idOrSlugParam(r.Task, "task_")
}

func (r *TestCaseRequisition) experimentParam() (sql.NamedArg, bool) {
	return idOrSlugParam(r.Experiment, "experiment_")
}

// idOrSlugParam binds value as either a ULID id or slug named argument.
func idOrSlugParam(value, prefix string) (sql.NamedArg, bool) {
	if value == "" {
		return sql.NamedArg{}, false
	}
	if id, err := ulid.Parse(value); err == nil {
		return sql.NamedArg{Name: prefix + "id", Value: id}, true
	}
	return sql.NamedArg{Name: prefix + "slug", Value: value}, true
}

//=============================================================================
// Service
//=============================================================================

// Service collects and imports test case crates.
type Service struct {
	Store *store.Store
	Blobs blobs.Store
}

// Open opens a requisition service from store and optional blob storage.
func Open(st *store.Store, blobStore blobs.Store) *Service {
	return &Service{Store: st, Blobs: blobStore}
}

//=============================================================================
// Collect
//=============================================================================

// RequisitionTestCases loads the latest version of each selected test case into a crate.
func (s *Service) RequisitionTestCases(ctx context.Context, req TestCaseRequisition) (*TestCaseCrate, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if s == nil || s.Store == nil {
		return nil, fmt.Errorf("requisition: store is required")
	}
	if s.Blobs == nil {
		return nil, fmt.Errorf("requisition: blob store is required")
	}

	var drafts []exportedDraft
	if err := s.Store.WithReadOnly(ctx, func(tx *store.Txn) error {
		testCaseIDs, err := s.resolveTestCaseIDs(tx, req)
		if err != nil {
			return err
		}
		drafts = make([]exportedDraft, 0, len(testCaseIDs))
		for _, testCaseID := range testCaseIDs {
			draft, err := s.collectTestCase(ctx, tx, testCaseID)
			if err != nil {
				return err
			}
			drafts = append(drafts, draft)
		}
		return nil
	}); err != nil {
		return nil, err
	}

	titles := make([]string, len(drafts))
	for i, draft := range drafts {
		titles[i] = draft.complete.Title
	}
	slugs := uniqueSlugs(titles)

	out := &TestCaseCrate{Cases: make([]CrateTestCase, len(drafts))}
	for i, draft := range drafts {
		out.Cases[i] = CrateTestCase{
			Slug:  slugs[i],
			Case:  draft.complete,
			Files: draft.files,
		}
	}
	sort.Slice(out.Cases, func(i, j int) bool { return out.Cases[i].Slug < out.Cases[j].Slug })
	return out, nil
}

//=============================================================================
// Collection Helpers
//=============================================================================

type exportedDraft struct {
	complete TestCaseComplete
	files    map[string][]byte
}

func (s *Service) collectTestCase(ctx context.Context, tx *store.Txn, testCaseID ulid.ULID) (exportedDraft, error) {
	tc, err := tx.RetrieveTestCase(testCaseID)
	if err != nil {
		return exportedDraft{}, err
	}

	version, err := s.loadLatestVersion(tx, tc)
	if err != nil {
		return exportedDraft{}, err
	}

	cursor, err := tx.ListTestCaseAttachments(filter.Where("test_case_version_id", filter.Eq, version.ID))
	if err != nil {
		return exportedDraft{}, err
	}
	attachmentRows, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return exportedDraft{}, err
	}

	mediaRows := make([]*models.Media, 0, len(attachmentRows))
	rawNames := make([]string, 0, len(attachmentRows))
	fileData := make([][]byte, 0, len(attachmentRows))
	for _, attachment := range attachmentRows {
		media, err := tx.RetrieveMedia(attachment.MediaID)
		if err != nil {
			return exportedDraft{}, err
		}
		rc, err := s.Blobs.GetByHash(ctx, hex.EncodeToString(media.Checksum))
		if err != nil {
			return exportedDraft{}, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return exportedDraft{}, err
		}

		mediaRows = append(mediaRows, media)
		rawNames = append(rawNames, media.Name)
		fileData = append(fileData, data)
	}

	names := uniqueNames(rawNames)
	files := make(map[string][]byte, len(names))
	for i, name := range names {
		files[name] = fileData[i]
	}

	complete := exportTestCaseComplete(tc, version, mediaRows)
	for i := range complete.Attachments {
		complete.Attachments[i].Name = names[i]
		complete.Attachments[i].FileSize = int64(len(fileData[i]))
	}

	return exportedDraft{complete: complete, files: files}, nil
}

func (s *Service) resolveTestCaseIDs(tx *store.Txn, req TestCaseRequisition) ([]ulid.ULID, error) {
	var (
		cursor tidal.Cursor[*models.TestCase]
		err    error
	)

	switch {
	case req.Agent != "":
		param, _ := req.agentParam()
		cursor, err = tx.ListTestCasesForAgent(param, &filter.Filter{})
	case req.Task != "":
		param, _ := req.taskParam()
		cursor, err = tx.ListTestCasesForTask(param, &filter.Filter{}, media.UnknownMediaType, modality.ZeroModality)
	case req.Experiment != "":
		param, _ := req.experimentParam()
		cursor, err = tx.ListTestCasesForExperiment(param, &filter.Filter{})
	default:
		ids := append([]ulid.ULID(nil), req.TestCases...)
		sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
		return ids, nil
	}
	if err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	rows, err := cursor.List()
	if err != nil {
		return nil, err
	}
	return testCaseIDs(rows), nil
}

func (s *Service) loadLatestVersion(tx *store.Txn, tc *models.TestCase) (*models.TestCaseVersion, error) {
	if tc.Latest != nil {
		return tc.Latest, nil
	}
	return tx.RetrieveLatestTestCaseVersion(tc.ID)
}

func testCaseIDs(rows []*models.TestCase) []ulid.ULID {
	seen := make(map[ulid.ULID]struct{}, len(rows))
	ids := make([]ulid.ULID, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		if _, ok := seen[row.ID]; ok {
			continue
		}
		seen[row.ID] = struct{}{}
		ids = append(ids, row.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Compare(ids[j]) < 0 })
	return ids
}
