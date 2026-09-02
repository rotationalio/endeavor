package capabilities

import (
	"database/sql/driver"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Provider is the generic capability boundary returned to task
// consumers. It embeds the tool provider so callers can use List and Invoke
// directly. Prompts and resources can be added here when they have consumers.
type Provider interface {
	ToolsProvider

	// TODO: Add prompt and resource accessors when Horizon has consumers for them.
}

// Content is one provider-independent result content item.
type Content struct {
	// TODO: Define the final multimodal representation when Horizon consumes images, audio, and embedded resources.
	Type string
	Text string
	Data json.RawMessage
}

// Capabilities are bitmasks that specify generic model capabilities for easier
// filtering as documented by the model provider.
type Capability uint16

const ZeroCapability = Capability(0)

type NullCapability struct {
	Capability Capability
	Valid      bool
}

const (
	Tools Capability = 1 << iota
	Reasoning
	WebSearch
)

var capabilities = [3]Capability{
	Tools,
	Reasoning,
	WebSearch,
}

var names = [3]string{
	"Tools",
	"Reasoning",
	"WebSearch",
}

var namesMap = map[string]Capability{
	"tools":     Tools,
	"reasoning": Reasoning,
	"websearch": WebSearch,
}

func Parse(val any) (Capability, error) {
	switch v := val.(type) {
	case string:
		arr := strings.Split(v, "|")
		return parseArray(arr)
	case []any:
		arr := make([]string, len(v))
		for i, v := range v {
			var ok bool
			if arr[i], ok = v.(string); !ok {
				return 0, fmt.Errorf("cannot parse %T into Capability", v)
			}
		}
		return parseArray(arr)
	case []string:
		return parseArray(v)
	case []byte:
		c := Capability(0)
		if err := c.UnmarshalBinary(v); err != nil {
			return 0, err
		}
		return c, nil
	case uint8:
		return Capability(v), nil
	case uint16:
		return Capability(v), nil
	case uint32:
		return Capability(v), nil
	case uint64:
		return Capability(v), nil
	case int8:
		return Capability(v), nil
	case int16:
		return Capability(v), nil
	case int32:
		return Capability(v), nil
	case int64:
		return Capability(v), nil
	case int:
		return Capability(v), nil
	case uint:
		return Capability(v), nil
	default:
		return 0, fmt.Errorf("cannot parse %T into Capability", val)
	}
}

func parseArray(arr []string) (Capability, error) {
	c := Capability(0)
	for _, v := range arr {
		if s := strings.TrimSpace(strings.ToLower(v)); s != "" {
			if n, ok := namesMap[s]; ok {
				c |= n
			} else {
				return Capability(0), fmt.Errorf("invalid capability %q", v)
			}
		}
	}
	return Capability(c), nil
}

func (c Capability) String() string {
	if c == 0 {
		return "None"
	}

	sb := strings.Builder{}
	prev := false

	for i, capability := range capabilities {
		if c&capability != 0 {
			if prev {
				sb.WriteString(" | ")
			}
			sb.WriteString(names[i])
			prev = true
		}
	}

	s := sb.String()
	if s == "" {
		return "Unknown"
	}
	return s
}

func (c Capability) IsTools() bool {
	return c&Tools != 0
}

func (c Capability) IsReasoning() bool {
	return c&Reasoning != 0
}

func (c Capability) IsWebSearch() bool {
	return c&WebSearch != 0
}

func (c Capability) IsZero() bool {
	return c == 0
}

// Return the set of capabilities for easier validation checking.
func (c Capability) Kinds() map[Capability]struct{} {
	set := make(map[Capability]struct{})
	for _, capability := range capabilities {
		if c&capability != 0 {
			set[capability] = struct{}{}
		}
	}
	return set
}

// --- Conversion Helpers ---

func (c Capability) NullCapability() NullCapability {
	return NullCapability{Capability: c, Valid: c > 0}
}

func (n NullCapability) ToCapability() (c Capability, ok bool) {
	return n.Capability, n.Valid
}

//============================================================================
// Database Methods
//============================================================================

// Scan implements [sql.Scanner] for database storage and expects an unsigned integer
// value. Use SMALLINT (16 bit integers) for database storage.
func (c *Capability) Scan(src any) (err error) {
	if src == nil {
		*c = 0
		return nil
	}

	// Database drivers can return integers in various types.
	switch v := src.(type) {
	case []byte:
		var i int
		if i, err = strconv.Atoi(string(v)); err != nil {
			return err
		}
		*c = Capability(i)
	case int16:
		*c = Capability(v)
	case int32:
		*c = Capability(v)
	case int64:
		*c = Capability(v)
	case uint16:
		*c = Capability(v)
	case uint32:
		*c = Capability(v)
	case uint64:
		*c = Capability(v)
	case int:
		*c = Capability(v)
	case uint:
		*c = Capability(v)
	default:
		return fmt.Errorf("cannot scan %T into Capability", src)
	}

	return nil
}

// Driver implements [driver.Valuer] for database storage and returns a signed integer
// value. Use SMALLINT (16 bit integers) for database storage.
func (c Capability) Value() (driver.Value, error) {
	return int64(c), nil
}

// Scan implements [sql.Scanner] for database storage and expects an unsigned integer
// value. Use SMALLINT (16 bit integers) for database storage. This struct is used to
// store nullable capabilities in the database.
func (n *NullCapability) Scan(src any) (err error) {
	if src == nil {
		n.Capability, n.Valid = 0, false
		return nil
	}

	if err = n.Capability.Scan(src); err != nil {
		return err
	}

	n.Valid = n.Capability > 0
	return nil
}

// Driver implements [driver.Valuer] for database storage and returns a signed integer
// value. Use SMALLINT (16 bit integers) for database storage. This struct is used to
// store nullable capabilities in the database.
func (n NullCapability) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.Capability.Value()
}

//============================================================================
// Serialization and Deserialization
//============================================================================

// MarshalJSON returns the capability as a string array containing the names of the
// capabilities that are set. If the capability is zero valued then an empty array is
// returned. Even if there is only one capability set, an array is returned.
func (c Capability) MarshalJSON() ([]byte, error) {
	val := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		if c&capability != 0 {
			val = append(val, capability.String())
		}
	}
	return json.Marshal(val)
}

// UnmarshalJSON parses string arrays and strings into a capability.
func (c *Capability) UnmarshalJSON(data []byte) (err error) {
	// Parse data into a primitive type e.g. string or string array
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	var n Capability
	if n, err = Parse(v); err != nil {
		return err
	}

	*c = n
	return nil
}

// Returns the varint encoded binary representation of the capability.
func (c Capability) MarshalBinary() ([]byte, error) {
	buf := make([]byte, binary.MaxVarintLen16)
	n := binary.PutUvarint(buf, uint64(c))
	return buf[:n], nil
}

// Decodes the varint encoded binary representation of the capability.
func (c *Capability) UnmarshalBinary(data []byte) error {
	v, n := binary.Uvarint(data)
	if n <= 0 {
		return fmt.Errorf("invalid varint encoding: %d", n)
	}
	*c = Capability(v)
	return nil
}

// Returns the String representation of the capability.
func (c Capability) MarshalText() ([]byte, error) {
	return []byte(c.String()), nil
}

// Parses the String representation of the capability.
func (c *Capability) UnmarshalText(data []byte) (err error) {
	var o Capability
	if o, err = Parse(string(data)); err != nil {
		return err
	}
	*c = o
	return nil
}

// UnmarshalParam implements Gin's BindUnmarshaler so form/query binding accepts
// capability names (e.g. "tools") instead of only numeric bitmask values.
func (m *Capability) UnmarshalParam(param string) error {
	return m.UnmarshalText([]byte(param))
}
