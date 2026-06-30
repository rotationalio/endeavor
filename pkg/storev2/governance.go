package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
)

var modelGovernancePolicies *tidal.CRUD[*models.ModelGovernancePolicy] = tidal.New[*models.ModelGovernancePolicy]("model_governance_policies")

//===========================================================================
// SQL Statements
//===========================================================================

const listModelRestrictionsSQL = `
	WITH restrictions AS (
		SELECT policy_id FROM model_restrictions WHERE model_id=:model_id
	)
	SELECT %s FROM model_governance_policies WHERE id IN (SELECT policy_id FROM restrictions)
	ORDER BY created DESC
`

const restrictModelSQL = `
	INSERT INTO model_restrictions (model_id, policy_id)
		VALUES (:model_id, :policy_id)
	ON CONFLICT (model_id, policy_id) DO NOTHING
`

const deleteModelRestrictionSQL = `
	DELETE FROM model_restrictions
		WHERE model_id=:model_id AND policy_id=:policy_id
`

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListModelGovernancePolicies(filter filter.ListFilter) (tidal.Cursor[*models.ModelGovernancePolicy], error) {
	if b, ok := tx.Tx.(ModelGovernancePolicyStore); ok {
		return b.ListModelGovernancePolicies(filter)
	}
	return modelGovernancePolicies.List(tx.Tx, filter)
}

func (tx *Txn) CreateModelGovernancePolicy(policy *models.ModelGovernancePolicy) (sql.Result, error) {
	if b, ok := tx.Tx.(ModelGovernancePolicyStore); ok {
		return b.CreateModelGovernancePolicy(policy)
	}
	return modelGovernancePolicies.Create(tx.Tx, policy)
}

func (tx *Txn) RetrieveModelGovernancePolicy(id ulid.ULID) (*models.ModelGovernancePolicy, error) {
	if b, ok := tx.Tx.(ModelGovernancePolicyStore); ok {
		return b.RetrieveModelGovernancePolicy(id)
	}
	return modelGovernancePolicies.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateModelGovernancePolicy(policy *models.ModelGovernancePolicy) error {
	if b, ok := tx.Tx.(ModelGovernancePolicyStore); ok {
		return b.UpdateModelGovernancePolicy(policy)
	}
	return modelGovernancePolicies.Update(tx.Tx, policy)
}

func (tx *Txn) DeleteModelGovernancePolicy(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(ModelGovernancePolicyStore); ok {
		return b.DeleteModelGovernancePolicy(id)
	}
	return modelGovernancePolicies.Delete(tx.Tx, sql.Named("id", id))
}

// TODO: add tests
func (tx *Txn) ListModelRestrictions(modelID ulid.ULID) (_ tidal.Cursor[*models.ModelGovernancePolicy], err error) {
	if b, ok := tx.Tx.(ModelRestrictionsStore); ok {
		return b.ListModelRestrictions(modelID)
	}

	fields := strings.Join(modelGovernancePolicies.Fields(tidal.List), ", ")
	query := fmt.Sprintf(listModelRestrictionsSQL, fields)

	var rows *sql.Rows
	if rows, err = tx.Query(query, sql.Named("model_id", modelID)); err != nil {
		return nil, err
	}

	return store.Rows[*models.ModelGovernancePolicy](tx, rows), nil
}

// TODO: add tests
func (tx *Txn) RestrictModel(modelID, policyID ulid.ULID) error {
	if b, ok := tx.Tx.(ModelRestrictionsStore); ok {
		return b.RestrictModel(modelID, policyID)
	}

	_, err := tx.Exec(restrictModelSQL, sql.Named("model_id", modelID), sql.Named("policy_id", policyID))
	return err
}

// TODO: add tests
func (tx *Txn) DeleteModelRestriction(modelID, policyID ulid.ULID) error {
	if b, ok := tx.Tx.(ModelRestrictionsStore); ok {
		return b.DeleteModelRestriction(modelID, policyID)
	}

	_, err := tx.Exec(deleteModelRestrictionSQL, sql.Named("model_id", modelID), sql.Named("policy_id", policyID))
	return err
}

//============================================================================
// Store Methods
//============================================================================

// TODO: have the ListModelGovernancePolicies method return a tidal.Page[*models.ModelGovernancePolicy]
// so that we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of model governance policies.
func (s *Store) ListModelGovernancePolicies(ctx context.Context, filter filter.ListFilter) (out []*models.ModelGovernancePolicy, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.ModelGovernancePolicy]
		if cursor, terr = tx.ListModelGovernancePolicies(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateModelGovernancePolicy(ctx context.Context, policy *models.ModelGovernancePolicy) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateModelGovernancePolicy(policy)
		return err
	})
}

func (s *Store) RetrieveModelGovernancePolicy(ctx context.Context, id ulid.ULID) (policy *models.ModelGovernancePolicy, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		policy, terr = tx.RetrieveModelGovernancePolicy(id)
		return terr
	})
	return policy, err
}

func (s *Store) UpdateModelGovernancePolicy(ctx context.Context, policy *models.ModelGovernancePolicy) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateModelGovernancePolicy(policy)
	})
}

func (s *Store) DeleteModelGovernancePolicy(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteModelGovernancePolicy(id)
		return err
	})
}

func (s *Store) RestrictModel(ctx context.Context, modelID, policyID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.RestrictModel(modelID, policyID)
	})
}

func (s *Store) DeleteModelRestriction(ctx context.Context, modelID, policyID ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.DeleteModelRestriction(modelID, policyID)
	})
}
