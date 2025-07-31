package errors

import "errors"

var (
	ErrDSNParse              = errors.New("could not parse dsn")
	ErrInvalidDSN            = errors.New("invalid dsn, missing scheme or path")
	ErrUnknownScheme         = errors.New("unknown database scheme")
	ErrPathRequired          = errors.New("database path is required")
	ErrReadOnly              = errors.New("database is read-only")
	ErrAlreadyExists         = errors.New("record already exists in the database")
	ErrNotFound              = errors.New("record not found in the database")
	ErrMissingResults        = errors.New("missing results in the database query")
	ErrNoTransaction         = errors.New("no transaction in progress")
	ErrMissingAssociation    = errors.New("associated records are not cached on the model")
	ErrMissingReference      = errors.New("missing id of foreign key reference")
	ErrIDOnCreate            = errors.New("id is not allowed on create")
	ErrInvalidTemplateFormat = errors.New("invalid template format")
	ErrNoMessages            = errors.New("prompt template has no messages to render")
	ErrInvalidModel          = errors.New("could not create database model")
	ErrContextNotRenderable  = errors.New("could not render context as string")
)
