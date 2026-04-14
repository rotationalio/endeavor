package enum

//go:generate enumify -names resultTypeNames

type ResultType uint8

const (
	ResultUnknown ResultType = iota
	ResultUnexecuted
	ResultCanceled
	ResultFailure
	ResultSuccess
)

var resultTypeNames = []string{
	"unknown",
	"unexecuted",
	"canceled",
	"failure",
	"success",
}
