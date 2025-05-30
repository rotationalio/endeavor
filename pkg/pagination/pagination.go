package pagination

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

const (
	DefaultPageSize uint32 = 20
	MaxPageSize     uint32 = 1000
	CursorDuration         = 24 * time.Hour
)

// Cursor represents a pagination cursor that implements token-based pagination with
// start and end indices.
type Cursor struct {
	StartIndex string    `json:"start_index"`
	EndIndex   string    `json:"end_index"`
	PageSize   uint32    `json:"page_size"`
	ExpiresAt  time.Time `json:"expires_at"`
}

func New(startIndex, endIndex string, pageSize uint32) *Cursor {
	if pageSize == 0 || pageSize > MaxPageSize {
		pageSize = DefaultPageSize
	}

	return &Cursor{
		StartIndex: startIndex,
		EndIndex:   endIndex,
		PageSize:   pageSize,
		ExpiresAt:  time.Now().Add(CursorDuration),
	}
}

func Parse(token string) (cursor *Cursor, err error) {
	var data []byte
	if data, err = base64.RawURLEncoding.DecodeString(token); err != nil || len(data) == 0 {
		return nil, ErrUnparsableToken
	}

	cursor = &Cursor{}
	if err = json.Unmarshal(data, cursor); err != nil {
		return nil, ErrUnparsableToken
	}

	var expired bool
	if expired, err = cursor.IsExpired(); err != nil {
		return nil, err
	}

	if expired {
		return nil, ErrCursorExpired
	}

	return cursor, nil
}

func (c *Cursor) IsExpired() (bool, error) {
	if c.ExpiresAt.IsZero() {
		return false, ErrMissingExpiration
	}
	return time.Now().After(c.ExpiresAt), nil
}

func (c *Cursor) Token() (token string, err error) {
	var expired bool
	if expired, err = c.IsExpired(); err != nil {
		return "", err
	}

	if expired {
		return "", ErrCursorExpired
	}

	var data []byte
	if data, err = json.Marshal(c); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}
