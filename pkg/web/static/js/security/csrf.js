// The name of the CSRF token header to set.
const CSRF_HEADER = "X-Endeavor-CSRF-Token";
// The CSRF error header to check on 403 errors and the error reason that will
// be present for retryable errors.
const CSRF_ERROR_HEADER = "X-Endeavor-CSRF-Error";
const CSRF_ERROR_VALUE = "csrf_token_invalid";
// A header that is set to ensure retries happen only once.
const CSRF_RETRY_HEADER = "X-Endeavor-CSRF-Retry";
// Methods that require a CSRF token to be present.
const MUTATING_METHODS = new Set(["post", "put", "patch", "delete"]);
// The endpoint path that is used to bootstrap the CSRF token.
const CSRF_BOOTSTRAP_PATH = "/csrf";
// The token name for the CSRF token cookie.
const CSRF_COOKIE_NAME = "__Host-endeavor_csrf_token";
// TODO: remove the legacy cookie name once HTTPS is set up for development.
const CSRF_LEGACY_COOKIE_NAME = "endeavor_csrf_token";

// Share an in-flight bootstrap across concurrent failed requests.
let bootstrapPromise = null;

// Read the JavaScript-readable CSRF token cookie. The matching reference
// cookie remains HttpOnly and is verified by the server.
function getCookie(name) {
  const prefix = `${name}=`;
  return (
    document.cookie
      .split(";")
      .map((cookie) => cookie.trim())
      .find((cookie) => cookie.startsWith(prefix))
      ?.slice(prefix.length) || null
  );
}

// Add the current browser CSRF token to an HTMX request.
export function setCSRFHeader(headers) {
  // TODO: set up HTTPS for local development and remove the legacy fallback
  const token =
    getCookie(CSRF_COOKIE_NAME) || getCookie(CSRF_LEGACY_COOKIE_NAME);
  if (token) {
    headers[CSRF_HEADER] = token;
  }
}

// Refresh the CSRF cookies and reject non-successful bootstrap responses.
function bootstrapCSRF() {
  if (!bootstrapPromise) {
    bootstrapPromise = fetch(CSRF_BOOTSTRAP_PATH, {
      method: "GET",
      credentials: "include",
    })
      .then((response) => {
        if (!response.ok) {
          throw new Error(
            `CSRF bootstrap failed with status ${response.status}`,
          );
        }
      })
      .finally(() => {
        bootstrapPromise = null;
      });
  }
  return bootstrapPromise;
}

// Identify recoverable CSRF failures without retrying unrelated 403 responses.
function isCSRFError(xhr) {
  if (xhr?.status !== 403) {
    return false;
  }
  return xhr.getResponseHeader(CSRF_ERROR_HEADER) === CSRF_ERROR_VALUE;
}

// Refresh the token and replay the failed HTMX mutation once.
function retryAfterCSRFRefresh(event) {
  const requestConfig = event.detail?.requestConfig;
  const csrfError = isCSRFError(event.detail?.xhr);

  if (requestConfig?.csrfRetried && csrfError) {
    // The refreshed-token retry failed as well; do not retry indefinitely or
    // expose the low-level CSRF response through the generic error handler.
    event.preventDefault();
    notyf.error(
      "Your changes could not be saved after refreshing. Please reload the page fully and try again. Contact support if you continue to experience issues.",
    );
    return;
  }

  if (
    !requestConfig ||
    requestConfig.csrfRetried ||
    !MUTATING_METHODS.has(requestConfig.verb?.toLowerCase()) ||
    !csrfError
  ) {
    // 1) no configRequest
    // 2) already retried
    // 3) not a mutating method
    // 4) not a CSRF error
    return;
  }

  requestConfig.csrfRetried = true;
  event.preventDefault();

  bootstrapCSRF()
    .then(() => {
      const headers = { ...(requestConfig.headers || {}) };
      headers[CSRF_RETRY_HEADER] = "true"; // retry tracking
      setCSRFHeader(headers);

      // Retry the exact same request after the CSRF token is refreshed.
      htmx.ajax(requestConfig.verb, requestConfig.path, {
        source: event.detail.elt,
        target: requestConfig.target,
        swap: requestConfig.swap,
        values: requestConfig.parameters,
        headers,
      });
    })
    .catch(() => {
      notyf.error(
        "Your changes could not be saved. Please reload the page and try again.",
      );
    });
}

// Install global HTMX hooks for token injection and CSRF recovery.
export function installCSRFRecovery() {
  document.body.addEventListener("htmx:configRequest", (event) => {
    const headers = event.detail.headers;
    if (headers[CSRF_RETRY_HEADER] === "true") {
      event.detail.csrfRetried = true;
    }
    setCSRFHeader(headers);
  });

  document.body.addEventListener("htmx:responseError", (event) => {
    retryAfterCSRFRefresh(event);
  });
}
