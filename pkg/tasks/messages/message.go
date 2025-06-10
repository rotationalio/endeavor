package messages

// TaskMessages can be encoded into a map[string]any for serialization.
type TaskMessage interface {
	Name() string
	Args() []any
	Kwargs() (map[string]any, error)
}
