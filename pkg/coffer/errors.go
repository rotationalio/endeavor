package coffer

// Sentinel errors for coffer startup, hold, and operator flows.

import "errors"

var (
	// ErrInit indicates [Init] failed.
	ErrInit = errors.New("coffer: init failed")

	// ErrNilStore indicates a nil [store.CofferStore] was passed to coffer.
	ErrNilStore = errors.New("coffer: nil store")

	// ErrKeyNotRegistered indicates a configured key has no live DB row.
	ErrKeyNotRegistered = errors.New("coffer: key not registered")

	// ErrKeyRetired indicates a configured key row is retired.
	ErrKeyRetired = errors.New("coffer: key retired")

	// ErrKeyNamespaceMismatch indicates a DB row namespace does not match config.
	ErrKeyNamespaceMismatch = errors.New("coffer: key namespace mismatch")

	// ErrKeyEditionMismatch indicates a DB row locker edition does not match the locker.
	ErrKeyEditionMismatch = errors.New("coffer: key edition mismatch")

	// ErrActiveSetMismatch indicates config and DB active key sets differ.
	ErrActiveSetMismatch = errors.New("coffer: active key set mismatch")

	// ErrShibbolethFailed indicates shibboleth verification failed.
	ErrShibbolethFailed = errors.New("coffer: shibboleth verification failed")

	// ErrResolveKeyID wraps failures to parse key id from ciphertext.
	ErrResolveKeyID = errors.New("coffer: resolve key id")

	// ErrInvalidULIDLen indicates an invalid ULID byte length.
	ErrInvalidULIDLen = errors.New("coffer: invalid ulid length")

	// ErrRetireSameKey indicates retire was called with identical old and new keys.
	ErrRetireSameKey = errors.New("coffer: retire old and new key are the same")

	// ErrRetireSecretsRemain indicates secrets still reference the retiring key id.
	ErrRetireSecretsRemain = errors.New("coffer: secrets remain under retiring key")

	// ErrRetireConfirmMismatch indicates operator key-id confirmation failed.
	ErrRetireConfirmMismatch = errors.New("coffer: retire confirmation mismatch")

	// ErrRetireConfirmCanceled indicates the operator canceled retire confirmation.
	ErrRetireConfirmCanceled = errors.New("coffer: retire confirmation canceled")

	// ErrNamespaceHasLiveKey indicates --register targeted a namespace with a live key row.
	ErrNamespaceHasLiveKey = errors.New("coffer: namespace already has a live key")
)
