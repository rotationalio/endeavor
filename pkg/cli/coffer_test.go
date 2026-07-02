package cli_test

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/cli"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/x/purser"
)

// TestRunOperatorGenerate_writesValidX25519PEM creates a PKCS#8 X25519 private key file.
func TestRunOperatorGenerate_writesValidX25519PEM(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	var stderr bytes.Buffer
	err := cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output: out,
		Stdout: ioDiscard{},
		Stderr: &stderr,
	})
	require.NoError(t, err)

	pemBytes, err := os.ReadFile(out)
	require.NoError(t, err)
	block, _ := pem.Decode(pemBytes)
	require.NotNil(t, block)
	require.Equal(t, "PRIVATE KEY", block.Type)
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	require.NoError(t, err)
	_, ok := key.(*ecdh.PrivateKey)
	require.True(t, ok)
	require.Equal(t, ecdh.X25519(), key.(*ecdh.PrivateKey).Curve())
}

// TestRunOperatorGenerate_noRegisterWithoutDSN does not require a database DSN.
func TestRunOperatorGenerate_noRegisterWithoutDSN(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	err := cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output: out,
		Stderr: ioDiscard{},
	})
	require.NoError(t, err)
	require.FileExists(t, out)
}

// TestRunOperatorGenerate_registerRequiresDSN rejects registration without --dsn.
func TestRunOperatorGenerate_registerRequiresDSN(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	err := cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output:   out,
		Register: true,
		Stderr:   ioDiscard{},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "ENDEAVOR_DATABASE_URL")
}

// TestRejectLiveNamespace_register fails when the namespace already has a live key row.
func TestRejectLiveNamespace_register(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferKey2PEM)
	row := liveKeyRow(t, "acme", lck)
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnListCofferKeys = func(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
		return mock.SliceCursor([]*models.CofferKey{row}), nil
	}
	err = cli.RejectLiveNamespaceForTest(context.Background(), st, "acme")
	require.ErrorIs(t, err, coffer.ErrNamespaceHasLiveKey)
}

// TestRunOperatorGenerate_printEnv writes base64 PKCS#8 DER to stdout only.
func TestRunOperatorGenerate_printEnv(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	var stdout, stderr bytes.Buffer
	err := cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output:   out,
		PrintEnv: true,
		Stdout:   &stdout,
		Stderr:   &stderr,
	})
	require.NoError(t, err)

	pemBytes, err := os.ReadFile(out)
	require.NoError(t, err)
	block, _ := pem.Decode(pemBytes)
	require.NotNil(t, block)
	wantB64 := base64.StdEncoding.EncodeToString(block.Bytes)
	require.Contains(t, stdout.String(), wantB64)
	require.NotContains(t, stderr.String(), wantB64)
}

// TestRunOperatorGenerate_stderrOmitsPrivateKeyMaterial keeps PEM bytes off stderr.
func TestRunOperatorGenerate_stderrOmitsPrivateKeyMaterial(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	var stderr bytes.Buffer
	err := cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output: out,
		Stderr: &stderr,
	})
	require.NoError(t, err)

	pemBytes, err := os.ReadFile(out)
	require.NoError(t, err)
	lines := strings.Split(stderr.String(), "\n")
	require.NotEmpty(t, lines[0])
	require.True(t, strings.HasPrefix(lines[0], "coffer generate: generated: key_id="))
	require.NotContains(t, stderr.String(), "BEGIN")
	require.NotContains(t, stderr.String(), string(pemBytes))
}

// TestConfirmRetireKeyID_acceptsPrefixOrSuffix validates operator confirmation input.
func TestConfirmRetireKeyID_acceptsPrefixOrSuffix(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEM)
	hexID := hex.EncodeToString(lck.KeyID())
	n := cli.ConfirmKeyIDCharsForTest()
	require.NoError(t, cli.ConfirmRetireKeyIDForTest(lck.KeyID(), hexID[:n]))
	require.NoError(t, cli.ConfirmRetireKeyIDForTest(lck.KeyID(), hexID[len(hexID)-n:]))
}

// TestLockerFromPEMFile_readsX25519Key loads a PKCS#8 PEM written by generate.
func TestLockerFromPEMFile_readsX25519Key(t *testing.T) {
	out := filepath.Join(t.TempDir(), "key.pem")
	require.NoError(t, cli.RunCofferGenerate(context.Background(), cli.CofferGenerateOptions{
		Output: out,
		Stderr: ioDiscard{},
	}))

	lck, err := cli.LockerFromPEMFileForTest(out)
	require.NoError(t, err)
	require.NotEmpty(t, lck.KeyID())
	require.Equal(t, "v1", lck.Edition())
}

// TestConfirmRetireKeyID_rejectsMismatch returns [ErrRetireConfirmMismatch] on bad input.
func TestConfirmRetireKeyID_rejectsMismatch(t *testing.T) {
	lck := testLocker(t, conftest.TestCofferDefaultPEM)
	err := cli.ConfirmRetireKeyIDForTest(lck.KeyID(), "00000")
	require.ErrorIs(t, err, coffer.ErrRetireConfirmMismatch)
}

// ioDiscard is a writable sink that discards output.
type ioDiscard struct{}

// Write implements [io.Writer].
func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }

// testLocker returns a locker built from a conftest base64 key constant.
func testLocker(t *testing.T, pemKey string) purser.Locker {
	t.Helper()
	lck, err := config.CofferKey(pemKey).Locker()
	require.NoError(t, err)
	return lck
}

// liveKeyRow builds a non-retired coffer_keys row for ns with shibboleth sealed by lck.
func liveKeyRow(t *testing.T, ns string, lck purser.Locker) *models.CofferKey {
	t.Helper()
	row, err := coffer.NewCofferKeyRow(ns, lck)
	require.NoError(t, err)
	return row
}
