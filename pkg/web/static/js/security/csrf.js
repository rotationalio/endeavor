// Endeavor CSRF contract.
const ENDEAVOR_CSRF_HEADER = "X-Endeavor-CSRF-Token";
const ENDEAVOR_CSRF_ERROR_HEADER = "X-Endeavor-CSRF-Error";
const ENDEAVOR_CSRF_ERROR_VALUE = "csrf_token_invalid";
const ENDEAVOR_CSRF_RETRY_HEADER = "X-Endeavor-CSRF-Retry";
const ENDEAVOR_CSRF_BOOTSTRAP_PATH = "/csrf";
const ENDEAVOR_CSRF_COOKIE = "__Host-endeavor_csrf_token";
// TODO: remove the legacy cookie name once HTTPS is set up for development.
const ENDEAVOR_LEGACY_CSRF_COOKIE = "endeavor_csrf_token";

// Quarterdeck CSRF contract supplied by the page template.
const QUARTERDECK_ORIGIN_META = "quarterdeck-origin";
const QUARTERDECK_CSRF_COOKIE_META = "quarterdeck-csrf-cookie";
const QUARTERDECK_CSRF_HEADER_META = "quarterdeck-csrf-header";
const QUARTERDECK_CSRF_BOOTSTRAP_PATH = "/csrf";

// Methods that can change server state and therefore require CSRF protection.
const MUTATING_METHODS = new Set(["post", "put", "patch", "delete"]);

// Share in-flight work across both entry points and concurrent requests.
let endeavorBootstrapPromise = null;
let quarterdeckBootstrapPromise = null;
let installed = false;

// Read a content value from a named metadata element.
function getMetaContent(name) {
  return document.querySelector(`meta[name="${name}"]`)?.content || "";
}

// Read a JavaScript-readable cookie without exposing HttpOnly cookies.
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

// Resolve a request path to its origin and fail closed for malformed URLs.
function getRequestOrigin(path) {
  if (!path) {
    return null;
  }

  try {
    return new URL(path, window.location.href).origin;
  } catch (_) {
    return null;
  }
}

// Read and validate the public Quarterdeck origin and CSRF names.
function getQuarterdeckConfig() {
  const origin = getMetaContent(QUARTERDECK_ORIGIN_META);
  const cookieName = getMetaContent(QUARTERDECK_CSRF_COOKIE_META);
  const headerName = getMetaContent(QUARTERDECK_CSRF_HEADER_META);

  if (!origin || !cookieName || !headerName) {
    return null;
  }

  try {
    const parsedOrigin = new URL(origin);
    if (!["http:", "https:"].includes(parsedOrigin.protocol)) {
      return null;
    }

    return {
      origin: parsedOrigin.origin,
      cookieName,
      headerName,
    };
  } catch (_) {
    return null;
  }
}

// Add only the CSRF header belonging to the request's exact origin.
function setCSRFHeader(headers, path, quarterdeck) {
  const requestOrigin = getRequestOrigin(path);

  if (requestOrigin === window.location.origin) {
    // TODO: set up HTTPS for local development and remove the legacy fallback.
    const token =
      getCookie(ENDEAVOR_CSRF_COOKIE) || getCookie(ENDEAVOR_LEGACY_CSRF_COOKIE);
    if (token) {
      headers[ENDEAVOR_CSRF_HEADER] = token;
    }
    return;
  }

  if (quarterdeck && requestOrigin === quarterdeck.origin) {
    const token = getCookie(quarterdeck.cookieName);
    if (token) {
      headers[quarterdeck.headerName] = token;
    }
  }
}

// Remove known CSRF headers that do not belong on this request origin.
function removeForeignCSRFHeaders(headers, path, quarterdeck) {
  const requestOrigin = getRequestOrigin(path);

  if (requestOrigin !== window.location.origin) {
    delete headers[ENDEAVOR_CSRF_HEADER];
    delete headers[ENDEAVOR_CSRF_RETRY_HEADER];
  }

  if (quarterdeck && requestOrigin !== quarterdeck.origin) {
    delete headers[quarterdeck.headerName];
  }
}

// Refresh Endeavor's CSRF cookies and reject non-successful responses.
function bootstrapEndeavorCSRF() {
  if (!endeavorBootstrapPromise) {
    endeavorBootstrapPromise = fetch(ENDEAVOR_CSRF_BOOTSTRAP_PATH, {
      method: "GET",
      credentials: "include",
    })
      .then((response) => {
        if (!response.ok) {
          throw new Error(
            `Endeavor CSRF bootstrap failed with status ${response.status}`,
          );
        }
      })
      .finally(() => {
        endeavorBootstrapPromise = null;
      });
  }

  return endeavorBootstrapPromise;
}

// Request Quarterdeck's CSRF cookies from its exact configured origin.
function bootstrapQuarterdeckCSRF(quarterdeck) {
  if (!quarterdeck) {
    return Promise.resolve();
  }

  if (!quarterdeckBootstrapPromise) {
    const endpoint = new URL(
      QUARTERDECK_CSRF_BOOTSTRAP_PATH,
      quarterdeck.origin,
    );

    quarterdeckBootstrapPromise = fetch(endpoint, {
      method: "GET",
      credentials: "include",
    })
      .then((response) => {
        if (!response.ok) {
          throw new Error(
            `Quarterdeck CSRF bootstrap failed with status ${response.status}`,
          );
        }
      })
      .finally(() => {
        quarterdeckBootstrapPromise = null;
      });
  }

  return quarterdeckBootstrapPromise;
}

// Identify recoverable Endeavor CSRF failures without retrying Quarterdeck responses.
function isEndeavorCSRFError(xhr, path) {
  if (
    getRequestOrigin(path) !== window.location.origin ||
    xhr?.status !== 403
  ) {
    return false;
  }

  return (
    xhr.getResponseHeader(ENDEAVOR_CSRF_ERROR_HEADER) ===
    ENDEAVOR_CSRF_ERROR_VALUE
  );
}

// Show a user-facing message when a recovered request still cannot be saved.
function showCSRFSaveError(message) {
  if (typeof notyf !== "undefined") {
    notyf.error(message);
  }
}

// Refresh the Endeavor token and replay the failed same-origin mutation once.
function retryAfterCSRFRefresh(event) {
  const requestConfig = event.detail?.requestConfig;
  const csrfError = isEndeavorCSRFError(event.detail?.xhr, requestConfig?.path);

  if (requestConfig?.csrfRetried && csrfError) {
    // Do not retry indefinitely or expose the low-level CSRF response.
    event.preventDefault();
    showCSRFSaveError(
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
    return;
  }

  requestConfig.csrfRetried = true;
  event.preventDefault();

  bootstrapEndeavorCSRF()
    .then(() => {
      const headers = { ...(requestConfig.headers || {}) };
      headers[ENDEAVOR_CSRF_RETRY_HEADER] = "true";
      setCSRFHeader(headers, requestConfig.path, null);

      // Retry the exact same request after the Endeavor token is refreshed.
      htmx.ajax(requestConfig.verb, requestConfig.path, {
        source: event.detail.elt,
        target: requestConfig.target,
        swap: requestConfig.swap,
        values: requestConfig.parameters,
        headers,
      });
    })
    .catch(() => {
      showCSRFSaveError(
        "Your changes could not be saved. Please reload the page and try again.",
      );
    });
}

// Add origin-aware headers and the Endeavor-only response recovery handler.
export function installCSRF() {
  if (installed) {
    return;
  }
  installed = true;

  const quarterdeck = getQuarterdeckConfig();
  if (quarterdeck) {
    // Bootstrap failure intentionally leaves requests without a CSRF header.
    bootstrapQuarterdeckCSRF(quarterdeck).catch(() => {
      // Do not log or expose CSRF token/bootstrap details to the page.
    });
  }

  document.body.addEventListener("htmx:configRequest", (event) => {
    const { headers, path } = event.detail;

    // HTMX requests render HTML fragments unless a caller explicitly handles JSON.
    headers["Accept"] = "text/html";
    removeForeignCSRFHeaders(headers, path, quarterdeck);

    if (headers[ENDEAVOR_CSRF_RETRY_HEADER] === "true") {
      event.detail.csrfRetried = true;
    }
    setCSRFHeader(headers, path, quarterdeck);
  });

  document.body.addEventListener("htmx:responseError", (event) => {
    retryAfterCSRFRefresh(event);
  });
}
