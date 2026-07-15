package suite

import (
	"time"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Shared mock BaseModel values for prepare/scan tests.
var (
	MockULID     = ulid.ULID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
	MockNullULID = ulid.NullULID{ULID: MockULID, Valid: true}
	MockCreated  = time.Date(2026, 1, 2, 15, 16, 17, 0, time.UTC).Truncate(time.Millisecond)
	MockModified = time.Date(2026, 2, 3, 16, 17, 18, 0, time.UTC).Truncate(time.Millisecond)
	MockBase     = tidal.BaseModel{ID: MockULID, Created: fields.Time(MockCreated), Modified: fields.Time(MockModified)}
)
