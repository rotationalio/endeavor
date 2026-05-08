package mcp

// This file contains the functions for persisting integration statuses.

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// setIntegrationStatus writes integration status via the gateway store and maps
// [endeavorerrs.ErrNotFound] to [ErrIntegrationNotFound].
func setIntegrationStatus(ctx context.Context, integrationID ulid.ULID, status enum.IntegrationStatus) (err error) {
	gw, ok := SnapshotGateway()
	if !ok {
		return ErrMCPShutdown
	}
	return updateIntegrationStatus(ctx, gw, integrationID, status)
}

// updateIntegrationStatus writes integration status via gw's store and maps
// [endeavorerrs.ErrNotFound] to [ErrIntegrationNotFound].
func updateIntegrationStatus(ctx context.Context, gw *Gateway, integrationID ulid.ULID, status enum.IntegrationStatus) (err error) {
	if err = gw.store.UpdateIntegrationStatus(ctx, integrationID, status); err == nil {
		return nil
	}
	if errors.Is(err, endeavorerrs.ErrNotFound) {
		return errors.Join(ErrIntegrationNotFound, err)
	}
	return err
}

// persistErrStatus maps a failure error to one of the integration statuses. If
// allowOAuthUpdate is true, then this function will persist an integration
// status even if an OAuth connect is in progress, otherwise it will skip
// persisting the status to prevent race conditions.
func persistErrStatus(ctx context.Context, integrationID ulid.ULID, failure error, allowOAuthUpdate bool) (written enum.IntegrationStatus, matchedFailure bool, persistErr error) {
	if failure == nil {
		return 0, false, nil
	}

	gw, ok := SnapshotGateway()
	if !ok {
		return 0, false, nil
	}

	// If the failure error maps to a status, persist the status.
	target, classified := statusFromErr(failure, nil)
	if classified {
		// If the OAuth connect is in progress and allowOAuthUpdate is false,
		// skip persisting the status.
		if oauthConnectInProgress(gw, integrationID) && !allowOAuthUpdate {
			rlog.DebugAttrs(ctx, "mcp: skip marking integration status; oauth connect job in progress",
				slog.String("integration_id", integrationID.String()))
			teltrace.AddSpanEvent(ctx, "mcp.persist_integration_status.skip_oauth_connect_busy")
			return 0, true, nil
		}

		// Persist the status.
		if persistErr = updateIntegrationStatus(ctx, gw, integrationID, target); persistErr != nil {
			return 0, true, persistErr
		}
		return target, true, nil
	}

	// If the failure error does not map to a status, persist an error status.
	if err := gw.store.AtomicUpdateIntegrationStatus(ctx, integrationID, enum.IntegrationStatusPending, enum.IntegrationStatusError); err != nil {
		if errors.Is(err, endeavorerrs.ErrNotFound) || errors.Is(err, endeavorerrs.ErrIntegrationStatusMismatch) {
			return 0, false, nil
		}
		return 0, false, err
	}
	return 0, false, nil
}

// statusFromErr maps transport/OAuth errors to [enum.IntegrationStatusRegRequired] or
// [enum.IntegrationStatusAuthRequired]. httpRecorder is optional: when non-nil,
// the last 401/403 response implies [enum.IntegrationStatusAuthRequired] before
// the error-chain heuristic.
func statusFromErr(err error, httpRecorder *lastHTTPStatusTransport) (status enum.IntegrationStatus, ok bool) {
	if err == nil {
		return 0, false
	}
	if errors.Is(err, oauthclient.ErrRegistrationRequired) {
		return enum.IntegrationStatusRegRequired, true
	}
	if errors.Is(err, oauthclient.ErrOAuthInteractiveRequired) {
		return enum.IntegrationStatusAuthRequired, true
	}
	if httpRecorder != nil {
		if code, seen := httpRecorder.lastStatusCode(); seen &&
			(code == http.StatusUnauthorized || code == http.StatusForbidden) {
			return enum.IntegrationStatusAuthRequired, true
		}
	}
	if chainAuthFail(err) {
		return enum.IntegrationStatusAuthRequired, true
	}
	return 0, false
}

// chainAuthFail reports whether err's unwrap chain looks like a 401/403
// streamable failure.
func chainAuthFail(err error) bool {
	sufU := ": " + http.StatusText(http.StatusUnauthorized)
	sufF := ": " + http.StatusText(http.StatusForbidden)
	var walk func(error) bool
	walk = func(e error) bool {
		if e == nil {
			return false
		}
		msg := e.Error()
		if strings.HasSuffix(msg, sufU) || strings.HasSuffix(msg, sufF) {
			return true
		}
		type unwrapperMulti interface{ Unwrap() []error }
		if mw, ok := e.(unwrapperMulti); ok {
			if slices.ContainsFunc(mw.Unwrap(), walk) {
				return true
			}
		}
		return walk(errors.Unwrap(e))
	}
	return walk(err)
}
