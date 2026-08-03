package requisition

import (
	"bytes"
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Import
//=============================================================================

// ImportTestCases inserts a crate into the database, creating new rows for every object.
func (s *Service) ImportTestCases(ctx context.Context, crate *TestCaseCrate) error {
	return s.importTestCases(ctx, ulid.ULID{}, crate)
}

// ImportTestCasesForTask inserts a crate into the database and associates every
// imported test case with the supplied task.
func (s *Service) ImportTestCasesForTask(ctx context.Context, taskID ulid.ULID, crate *TestCaseCrate) error {
	if taskID.IsZero() {
		return fmt.Errorf("requisition: task ID is required")
	}
	return s.importTestCases(ctx, taskID, crate)
}

func (s *Service) importTestCases(ctx context.Context, taskID ulid.ULID, crate *TestCaseCrate) error {
	if crate == nil {
		return fmt.Errorf("requisition: nil crate")
	}
	if s == nil || s.Store == nil {
		return fmt.Errorf("requisition: store is required")
	}

	return s.Store.WithTx(ctx, nil, func(tx *store.Txn) error {
		for _, exported := range crate.Cases {
			if err := s.importCrateTestCase(ctx, tx, taskID, exported); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) importCrateTestCase(ctx context.Context, tx *store.Txn, taskID ulid.ULID, exported CrateTestCase) error {
	testCase := importTestCase(exported.Case)
	if _, err := tx.CreateTestCase(testCase); err != nil {
		return err
	}

	version, err := importTestCaseVersion(testCase.ID, exported.Case)
	if err != nil {
		return err
	}
	if _, err := tx.CreateTestCaseVersion(version); err != nil {
		return err
	}

	if !taskID.IsZero() {
		if _, err := tx.CreateTaskTestCase(&models.TaskTestCase{
			TaskID:     taskID,
			TestCaseID: testCase.ID,
		}); err != nil {
			return err
		}
	}

	for _, attachment := range exported.Case.Attachments {
		data, ok := exported.Files[attachment.Name]
		if !ok {
			return fmt.Errorf("requisition: missing attachment file %q", attachment.Name)
		}

		media, err := s.findOrCreateMedia(ctx, tx, attachment, data)
		if err != nil {
			return err
		}

		row := &models.TestCaseAttachment{
			TestCaseVersionID: version.ID,
			MediaID:           media.ID,
		}
		if _, err := tx.CreateTestCaseAttachment(row); err != nil {
			return err
		}
	}

	return nil
}

func (s *Service) findOrCreateMedia(ctx context.Context, tx *store.Txn, attachment Attachment, data []byte) (*models.Media, error) {
	media, err := importMedia(attachment, data)
	if err != nil {
		return nil, err
	}
	if existing, ok, err := lookupMediaByChecksum(tx, media.Checksum); err != nil {
		return nil, err
	} else if ok {
		return existing, nil
	}

	if s.Blobs != nil {
		uri, err := s.Blobs.Put(ctx, bytes.NewReader(data))
		if err != nil && !errors.Is(err, errors.ErrAlreadyExists) {
			return nil, err
		}
		media.URI = uri
	}
	if _, err := tx.CreateMedia(media); err != nil {
		if errors.Is(err, errors.TidalErrAlreadyExists) {
			existing, ok, lookupErr := lookupMediaByChecksum(tx, media.Checksum)
			if lookupErr != nil {
				return nil, lookupErr
			}
			if !ok {
				return nil, err
			}
			return existing, nil
		}
		return nil, err
	}
	return media, nil
}

func lookupMediaByChecksum(tx *store.Txn, checksum []byte) (*models.Media, bool, error) {
	cursor, err := tx.ListMedia(&filter.Filter{})
	if err != nil {
		return nil, false, err
	}
	defer cursor.CloseRows()

	rows, err := cursor.List()
	if err != nil {
		return nil, false, err
	}
	for _, row := range rows {
		media, err := tx.RetrieveMedia(row.ID)
		if err != nil {
			return nil, false, err
		}
		if bytes.Equal(media.Checksum, checksum) {
			return media, true, nil
		}
	}
	return nil, false, nil
}
