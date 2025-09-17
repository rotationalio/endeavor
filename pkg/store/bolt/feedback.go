package bolt

import (
	"context"
	"encoding/json"

	"go.etcd.io/bbolt"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Review Methods
//===========================================================================

func (t *Transaction) CreateReview(review *models.Review) (err error) {
	// TODO: it would be better to cache buckets (honu collections eventually) on the
	// transaction so that we're not seeking back and forth in the B-tree on multiple
	// create/update operations.
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Reviews)); bucket == nil {
		// TODO: this should be a stricter error to cause a 500 instead of a 404
		return errors.ErrNotFound
	}

	// Create the ID and audit timestamps
	review.Create()

	// TODO: I'd prefer to use MarshalBinary here, updating the models so that we
	// can change our serialization method in one place.
	var data []byte
	if data, err = json.Marshal(review); err != nil {
		return err
	}

	if err = bucket.Put(review.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) CreateReview(ctx context.Context, review *models.Review) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateReview(review); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) GetReview(id ulid.ULID) (out *models.Review, err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Reviews)); bucket == nil {
		return nil, errors.ErrNotFound
	}

	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, errors.ErrNotFound
	}

	out = &models.Review{}
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetReview(ctx context.Context, id ulid.ULID) (out *models.Review, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetReview(id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (t *Transaction) ListReviews(experimentID ulid.ULID, page *models.ULIDCursor) (out *models.ReviewPage, err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Reviews)); bucket == nil {
		return nil, errors.ErrNotFound
	}

	out = &models.ReviewPage{
		Reviews: make([]*models.Review, 0),
	}

	cursor := NewPageCursor(bucket, page)
	n := uint32(0)

	for cursor.Next() {
		review := &models.Review{}
		if err = json.Unmarshal(cursor.Value(), review); err != nil {
			return nil, err
		}

		if experimentID.Compare(review.ExperimentID) != 0 {
			continue
		}

		n++
		if page != nil && n >= page.PageSize()+1 {
			break
		}
		out.Reviews = append(out.Reviews, review)
	}

	if page != nil {
		if len(out.Reviews) > 0 {
			out.Page = models.NewPage(page, out.Reviews[0].ID, out.Reviews[len(out.Reviews)-1].ID, n)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, n)
		}
	}
	return out, nil
}

func (s *Store) ListReviews(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.ReviewPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListReviews(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (t *Transaction) UpdateReview(review *models.Review) (err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Reviews)); bucket == nil {
		return errors.ErrNotFound
	}

	// Retrieve the existing review to preserve foreign keys relationships
	// NOTE: using the transaction makes this simpler but that's also why we should
	// cache the buckets on the transaction object because this will cause extra seeks
	// on the database cursor when GetReview allocates its own bucket.
	var existing *models.Review
	if existing, err = t.GetReview(review.ID); err != nil {
		return err
	}

	// Update the review timestamps
	review.Update(existing.BaseModel)
	review.ExperimentID = existing.ExperimentID
	review.UserID = existing.UserID

	var data []byte
	if data, err = json.Marshal(review); err != nil {
		return err
	}

	if err = bucket.Put(review.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) UpdateReview(ctx context.Context, review *models.Review) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateReview(review); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) DeleteReview(id ulid.ULID) (err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Reviews)); bucket == nil {
		return errors.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}
	return nil
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteReview(id); err != nil {
		return err
	}

	return tx.Commit()
}

//===========================================================================
// Feedback Methods
//===========================================================================

func (t *Transaction) CreateFeedback(feedback *models.Feedback) (err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return errors.ErrNotFound
	}

	// Create the ID and audit timestamps
	feedback.Create()

	var data []byte
	if data, err = json.Marshal(feedback); err != nil {
		return err
	}

	if err = bucket.Put(feedback.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) CreateFeedback(ctx context.Context, feedback *models.Feedback) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateFeedback(feedback); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) GetFeedback(id ulid.ULID) (out *models.Feedback, err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return nil, errors.ErrNotFound
	}

	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, errors.ErrNotFound
	}

	out = &models.Feedback{}
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetFeedback(ctx context.Context, id ulid.ULID) (out *models.Feedback, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetFeedback(id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (t *Transaction) GenerationFeedback(generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return nil, errors.ErrNotFound
	}

	// TODO: this searches the entire feedback bucket which is inefficient. We need
	// to add indexes to Honu so that we can look up feedback by generationID and userID.
	cursor := NewPageCursor(bucket, nil)
	for cursor.Next() {
		feedback := &models.Feedback{}
		if err = json.Unmarshal(cursor.Value(), feedback); err != nil {
			return nil, err
		}

		if generationID.Compare(feedback.GenerationID) == 0 && userID.Compare(feedback.UserID) == 0 {
			return feedback, nil
		}
	}

	return nil, errors.ErrNotFound
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GenerationFeedback(generationID, userID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (t *Transaction) ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return nil, errors.ErrNotFound
	}

	out := &models.FeedbackPage{
		Feedback: make([]*models.Feedback, 0),
	}

	cursor := NewPageCursor(bucket, page)
	n := uint32(0)

	for cursor.Next() {
		feedback := &models.Feedback{}
		if err := json.Unmarshal(cursor.Value(), feedback); err != nil {
			return nil, err
		}

		if experimentID.Compare(feedback.ExperimentID) != 0 {
			continue
		}

		n++
		if page != nil && n >= page.PageSize()+1 {
			break
		}
		out.Feedback = append(out.Feedback, feedback)
	}

	if page != nil {
		if len(out.Feedback) > 0 {
			out.Page = models.NewPage(page, out.Feedback[0].ID, out.Feedback[len(out.Feedback)-1].ID, n)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, n)
		}
	}

	return nil, nil
}

func (s *Store) ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (out *models.FeedbackPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListFeedback(experimentID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (t *Transaction) UpdateFeedback(feedback *models.Feedback) (err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return errors.ErrNotFound
	}

	// Retrieve the existing feedback to preserve foreign keys relationships
	var existing *models.Feedback
	if existing, err = t.GetFeedback(feedback.ID); err != nil {
		return err
	}

	// Update the feedback timestamps
	feedback.Update(existing.BaseModel)
	feedback.GenerationID = existing.GenerationID
	feedback.UserID = existing.UserID
	feedback.ExperimentID = existing.ExperimentID
	feedback.TestCaseID = existing.TestCaseID

	var data []byte
	if data, err = json.Marshal(feedback); err != nil {
		return err
	}

	if err = bucket.Put(feedback.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) UpdateFeedback(ctx context.Context, feedback *models.Feedback) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateFeedback(feedback); err != nil {
		return err
	}

	return tx.Commit()
}

func (t *Transaction) DeleteFeedback(id ulid.ULID) (err error) {
	var bucket *bbolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Feedback)); bucket == nil {
		return errors.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}
	return nil
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteFeedback(id); err != nil {
		return err
	}

	return tx.Commit()
}
