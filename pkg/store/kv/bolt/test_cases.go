package bolt

import (
	"context"
	"encoding/json"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/namespace"
	"github.com/rotationalio/endeavor/pkg/store/models"
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/ulid"
)

func createTestCase(tx *bolt.Tx, testCase *models.TestCase) (err error) {
	// Marshal the test case to bytes
	var data []byte
	if data, err = json.Marshal(testCase); err != nil {
		return err
	}

	// Store the test case in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.TestCases)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(testCase.ID[:], data)
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateTestCase(ctx, testCase); err != nil {
		return err
	}

	return tx.Commit()
}

func getTestCase(tx *bolt.Tx, id ulid.ULID) (out *models.TestCase, err error) {
	out = &models.TestCase{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.TestCases)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the test case by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the test case data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (out *models.TestCase, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetTestCase(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func listTestCases(tx *bolt.Tx, taskID ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.TestCases)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	cursor := NewPageCursor(bucket, page)
	testCases := make([]*models.TestCase, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		testcase := &models.TestCase{}
		if err = json.Unmarshal(cursor.Value(), testcase); err != nil {
			return nil, err
		}

		if testcase.TaskID.Compare(taskID) != 0 {
			continue
		}

		numObjects++
		if page != nil && numObjects <= page.PageSize() {
			continue
		}

		testCases = append(testCases, testcase)
	}

	out = &models.TestCasePage{
		TestCases: testCases,
	}
	if page != nil {
		if len(testCases) > 0 {
			out.Page = models.NewPage(page, testCases[0].ID, testCases[len(testCases)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}
	return out, nil
}

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListTestCases(ctx, taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func updateTestCase(tx *bolt.Tx, testCase *models.TestCase) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.TestCases)); bucket == nil {
		return dberr.ErrNotFound
	}

	var data []byte
	if data, err = json.Marshal(testCase); err != nil {
		return err
	}

	if err = bucket.Put(testCase.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateTestCase(ctx, testCase); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func deleteTestCase(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.TestCases)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteTestCase(ctx, id); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}
