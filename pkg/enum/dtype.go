package enum

//go:generate enumify -names dataTypeNames
type DataType uint8

const (
	DataTypeUnknown DataType = iota
	DataTypeBoolean
	DataTypeUInt
	DataTypeInt
	DataTypeFloat
	DataTypeString
	DataTypeDate
	DataTypeDocument
)

var dataTypeNames = []string{
	"unknown",
	"boolean",
	"uint",
	"int",
	"float",
	"string",
	"date",
	"document",
}
