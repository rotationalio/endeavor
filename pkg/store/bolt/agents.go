package bolt

import (
	"context"
	"encoding/json"

	bolt "go.etcd.io/bbolt"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
	"go.rtnl.ai/ulid"
)

func createAgent(tx *bolt.Tx, in *models.Agent) (err error) {
	// Marshal the agent to bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the agent in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Agents)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateAgent(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func getAgent(tx *bolt.Tx, id ulid.ULID) (out *models.Agent, err error) {
	out = &models.Agent{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Agents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the agent by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the agent data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetAgent(ctx, id); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}

func listAgents(tx *bolt.Tx, prevPage *models.ULIDCursor) (out *models.AgentPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Agents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	cursor := NewPageCursor(bucket, prevPage)
	agents := make([]*models.Agent, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		agent := &models.Agent{}
		if err = json.Unmarshal(cursor.Value(), agent); err != nil {
			return nil, err
		}

		numObjects++
		if prevPage != nil && numObjects >= prevPage.PageSize()+1 {
			break
		}
		agents = append(agents, agent)
	}

	// Create a cursor for the next page
	out = &models.AgentPage{
		Agents: agents,
	}
	if prevPage != nil {
		if len(agents) > 0 {
			out.Page = models.NewPage(prevPage, agents[0].ID, agents[len(agents)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numObjects)
		}
	}

	return out, nil
}

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListAgents(ctx, page); err != nil {
		return nil, err
	}

	return out, tx.Commit()
}

func updateAgent(tx *bolt.Tx, in *models.Agent) (err error) {
	// Marshal the agent into bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the agent in the database
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Agents)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateAgent(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteAgent(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Agents)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the agent by ID
	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteAgent(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}

func putAgentID(tx *bolt.Tx, in *models.Agent) (err error) {
	// Store the slug in the index bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.AgentsIndex)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put([]byte(in.Slug), in.ID[:])
}

func deleteAgentID(tx *bolt.Tx, slug string) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.AgentsIndex)); bucket == nil {
		return dberr.ErrNotFound
	}

	// Delete the slug index entry
	if err = bucket.Delete([]byte(slug)); err != nil {
		return err
	}

	return nil
}

func getAgentID(tx *bolt.Tx, slug string) (id ulid.ULID, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.AgentsIndex)); bucket == nil {
		return ulid.Null, dberr.ErrNotFound
	}

	var data []byte
	if data = bucket.Get([]byte(slug)); data == nil {
		return ulid.Null, dberr.ErrNotFound
	}

	return ulid.Parse(data)
}

func (s *Store) GetAgentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return ulid.Null, err
	}
	defer tx.Rollback()

	if id, err = tx.GetAgentID(ctx, slug); err != nil {
		return ulid.Null, err
	}

	return id, tx.Commit()
}
