package oauth

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Client Registration Storage
//=============================================================================

// LoadClient retrieves a reusable OIDC client registration.
func (r *Repository) LoadClient(_ context.Context, key ClientKey) (*ClientRecord, error) {
	cursor, err := crud.OAuthClients.List(r.tx, filter.Where("issuer", filter.Eq, key.Issuer))
	if err != nil {
		return nil, err
	}
	rows, err := cursor.List()
	cursor.CloseRows()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Registration != key.Registration {
			continue
		}
		if key.ClientID != "" && (!row.ClientID.Valid || row.ClientID.String != key.ClientID) {
			continue
		}
		return clientRecord(row), nil
	}
	return nil, errors.ErrNotFound
}

// LoadClientByID retrieves a reusable OIDC client registration by ID.
func (r *Repository) LoadClientByID(_ context.Context, clientID ulid.ULID) (*ClientRecord, error) {
	row, err := crud.OAuthClients.Retrieve(r.tx, sql.Named("id", clientID))
	if err != nil {
		return nil, err
	}
	return clientRecord(row), nil
}

// SaveClient persists registration metadata and encrypted client-secret
// material; if the record id is set, updates the current row, otherwise
// inserts a new row.
func (r *Repository) SaveClient(ctx context.Context, client ClientRecord, secret ClientSecretMaterial) error {
	row := &models.OAuthClient{
		BaseModel:               tidal.BaseModel{ID: client.ID},
		Issuer:                  client.Key.Issuer,
		ClientID:                sql.NullString{String: client.Key.ClientID, Valid: client.Key.ClientID != ""},
		ClientSecretID:          client.ClientSecretRef,
		Registration:            client.Key.Registration,
		AuthEndpoint:            sql.NullString{String: client.AuthorizationEndpoint, Valid: client.AuthorizationEndpoint != ""},
		TokenEndpoint:           sql.NullString{String: client.TokenEndpoint, Valid: client.TokenEndpoint != ""},
		RegistrationEndpoint:    sql.NullString{String: client.RegistrationEndpoint, Valid: client.RegistrationEndpoint != ""},
		TokenEndpointAuthMethod: sql.NullString{String: string(client.TokenEndpointAuthMethod), Valid: client.TokenEndpointAuthMethod != ""},
		Scopes:                  fields.NullStringArray{StringArray: client.Scopes, Valid: client.Scopes != nil},
	}

	var oldSecret ulid.NullULID
	var exists bool
	if !client.ID.IsZero() {
		old, err := crud.OAuthClients.Retrieve(r.tx, sql.Named("id", client.ID))
		if err == nil {
			exists = true
			oldSecret = old.ClientSecretID
			row.BaseModel.Created = old.Created
		} else if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, errors.TidalErrNotFound) {
			return err
		}
	}

	if secret.ClientSecret != "" {
		secrets, err := r.transactionSecrets()
		if err != nil {
			return err
		}
		id, err := secrets.Store(ctx, namespace.OAuthCredentials,
			credentials.OAuth2Client(client.Key.ClientID, secret.ClientSecret))
		if err != nil {
			return err
		}
		row.ClientSecretID = ulid.NullULID{ULID: id, Valid: true}
	}

	var err error
	if row.ID.IsZero() || !exists {
		_, err = crud.OAuthClients.Create(r.tx, row)
	} else {
		err = crud.OAuthClients.Update(r.tx, row)
	}
	if err != nil {
		return err
	}

	if oldSecret.Valid && oldSecret.ULID != row.ClientSecretID.ULID {
		if err := r.deleteOAuthSecret(ctx, oldSecret.ULID); err != nil {
			return err
		}
	}
	return nil
}

// DeleteClient removes a reusable OIDC client registration and its encrypted
// client secret.
func (r *Repository) DeleteClient(ctx context.Context, key ClientKey) error {
	client, err := r.LoadClient(ctx, key)
	if err != nil {
		return err
	}
	if _, err = crud.OAuthClients.Delete(r.tx, sql.Named("id", client.ID)); err != nil {
		return err
	}
	if client.ClientSecretRef.Valid {
		if err := r.deleteOAuthSecret(ctx, client.ClientSecretRef.ULID); err != nil {
			return err
		}
	}
	return nil
}

// LoadClientSecret retrieves and decrypts a client secret by its Coffer ID.
func (r *Repository) LoadClientSecret(ctx context.Context, secretID ulid.ULID) (string, error) {
	secrets, err := r.transactionSecrets()
	if err != nil {
		return "", err
	}
	creds, err := secrets.Load(ctx, namespace.OAuthCredentials, secretID)
	if err != nil {
		return "", err
	}
	_, secret, err := creds.OAuth2Client()
	return secret, err
}

// clientRecord converts the database representation of an OIDC client into
// the storage-layer record used by the OAuth manager.
func clientRecord(row *models.OAuthClient) *ClientRecord {
	return &ClientRecord{
		ID:                      row.ID,
		Key:                     ClientKey{Issuer: row.Issuer, ClientID: row.ClientID.String, Registration: row.Registration},
		ClientSecretRef:         row.ClientSecretID,
		AuthorizationEndpoint:   row.AuthEndpoint.String,
		TokenEndpoint:           row.TokenEndpoint.String,
		RegistrationEndpoint:    row.RegistrationEndpoint.String,
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethod(row.TokenEndpointAuthMethod.String),
		Scopes:                  append([]string(nil), row.Scopes.StringArray...),
		Modified:                row.Modified.Time(),
	}
}
