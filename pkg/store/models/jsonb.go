package models

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type JSONB []byte

var jsonNull = []byte("null")

func (j *JSONB) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	switch src := src.(type) {
	case []byte:
		*j = append((*j)[0:0], src...)
	case string:
		*j = append((*j)[0:0], src...)
	default:
		return fmt.Errorf("cannot scan %T into JSONB", src)
	}

	if bytes.Equal([]byte(*j), jsonNull) {
		*j = nil
	}
	return nil
}

func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return []byte(j), nil
}

func (j JSONB) IsNil() bool {
	return len(j) == 0
}

func (j JSONB) UnmarshalTo(dst any) error {
	if len(j) == 0 {
		return nil
	}
	return json.Unmarshal(j, dst)
}

func (j *JSONB) MarshalFrom(src any) error {
	if src == nil {
		*j = nil
		return nil
	}
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	*j = append((*j)[0:0], data...)
	return nil
}
