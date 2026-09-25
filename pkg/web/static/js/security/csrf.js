// -----------------------------------------------------------------------------
// CSRF contract and namespace configuration
// -----------------------------------------------------------------------------

// Each entry names one service's metadata prefix, origin, and other
// configuration.
const CSRF_NAMESPACE_DEFINITIONS = [
  {
    namespace: "endeavor",
    origin: () => window.location.origin,
    bootstrapPath: "/csrf",
    eager: false,
    deriveHTTPFallbackCookie: true,
  },
  {
    namespace: "quarterdeck",
    origin: (namespace) => getMetaContent(`${namespace}-origin`),
    bootstrapPath: "/csrf",
    eager: true,
  },
];

// Methods that can change server state and therefore require CSRF protection.
const MUTATING_METHODS = new Set(["post", "put", "patch", "delete"]);

// -----------------------------------------------------------------------------
// Module state
// -----------------------------------------------------------------------------

// If two requests discover an expired token at the same time, they share one
// refresh request instead of both requesting new cookies independently.
const bootstrapPromises = new Map();

// Prevent installing duplicate event listeners if this function is called more
// than once.
let installed = false;

// -----------------------------------------------------------------------------
// Public API
// -----------------------------------------------------------------------------

// Install the shared HTMX CSRF integration on the supplied event root, defaulting
// to the document body if no root is provided.
export function installCSRF(root = document.body) {
  if (installed) {
    return;
  }

  if (!root) {
    throw new Error("Cannot install CSRF handlers without a root element");
  }

  const namespaces = CSRF_NAMESPACE_DEFINITIONS.map(
    getNamespaceFromDefinition,
  ).filter(Boolean);

  // Add the token for the request's origin and remove tokens belonging to
  // other origins before HTMX sends the request.
  root.addEventListener("htmx:configRequest", (event) => {
    const { headers, path } = event.detail;
    removeForeignCSRFHeaders(headers, path, namespaces);

    const namespace = getNamespaceForPath(path, namespaces);
    if (namespace && headers[namespace.headers.retry] === "true") {
      // Mark the replay so a second CSRF response will not cause another retry.
      event.detail.csrfRetried = true;
    }

    setCSRFHeader(headers, path, namespaces);
  });

  // Intercept failed HTMX responses only when they identify a recoverable
  // CSRF failure for the request's namespace.
  root.addEventListener("htmx:responseError", (event) => {
    retryAfterCSRFRefresh(event, namespaces);
  });

  // Treat binary responses for download forms as a file download.
  root.addEventListener("htmx:beforeRequest", (event) => {
    if (event.detail.elt?.hasAttribute("data-csrf-download")) {
      event.detail.xhr.responseType = "blob";
    }
  });

  // Turn binary download responses into browser downloads instead of swapping into the page.
  root.addEventListener("htmx:beforeSwap", (event) => {
    if (!event.detail.elt?.hasAttribute("data-csrf-download")) {
      return;
    }

    const response = event.detail.xhr;
    if (!(response?.response instanceof Blob)) {
      return;
    }

    const download = document.createElement("a");
    download.href = URL.createObjectURL(response.response);
    download.download =
      response.getResponseHeader("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "").trim() ||
      "download";
    download.click();
    URL.revokeObjectURL(download.href);

    event.preventDefault();
  });

  // Some namespaces need to be bootstrapped eagerly, others are bootstrapped
  // on page navigations.
  for (const namespace of namespaces.filter(({ eager }) => eager)) {
    bootstrapCSRF(namespace).catch(() => {
      // Do not log or expose CSRF token/bootstrap details to the page.
    });
  }

  // Set this only after the handlers and bootstrap scheduling completed so a
  // failed installation can be attempted again.
  installed = true;
}

// Refresh the failed namespace and replay the failed mutation once.
function retryAfterCSRFRefresh(event, namespaces) {
  const requestConfig = event.detail?.requestConfig;
  const namespace = isCSRFError(
    event.detail?.xhr,
    requestConfig?.path,
    namespaces,
  );

  if (!namespace) {
    return;
  }

  // Do not retry indefinitely or expose the low-level CSRF response.
  if (requestConfig?.csrfRetried) {
    event.preventDefault();
    showCSRFSaveError(
      "Your changes could not be saved after refreshing. Please reload the page fully and try again. Contact support if you continue to experience issues.",
    );
    return;
  }

  // Don't retry on non-mutating requests.
  if (
    !requestConfig ||
    !MUTATING_METHODS.has(requestConfig.verb?.toLowerCase())
  ) {
    return;
  }

  // Stop HTMX's normal error handling while the token is refreshed and the
  // original mutation is replayed.
  requestConfig.csrfRetried = true;
  event.preventDefault();

  // Bootstrap the CSRF token for the request's origin, then replay the original
  // mutation with the updated headers.
  bootstrapCSRF(namespace)
    .then(() => {
      // Add a retry header to the original request's headers.
      const headers = { ...(requestConfig.headers || {}) };
      headers[namespace.headers.retry] = "true";
      setCSRFHeader(headers, requestConfig.path, namespaces);

      // Replay the same method, path, values, target, and swap behavior.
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

// -----------------------------------------------------------------------------
// Internal configuration, request, bootstrap, and browser helpers.
// -----------------------------------------------------------------------------

// Read one namespace from its page metadata and convert it into the common
// runtime shape used by request handling and retry logic. The definition's
// namespace is the metadata prefix; the actual CSRF namespace value comes from
// the rendered namespace metadata.
function getNamespaceFromDefinition(definition) {
  const metaPrefix = `${definition.namespace}-csrf`;
  const namespace = getMetaContent(`${metaPrefix}-namespace`);
  const cookieName = getMetaContent(`${metaPrefix}-cookie`);
  const tokenHeader = getMetaContent(`${metaPrefix}-header`);
  const origin = definition.origin(definition.namespace);

  // Require all CSRF metadata to be present.
  if (!namespace || !cookieName || !tokenHeader || !origin) {
    return null;
  }

  try {
    // Require the origin to be a valid HTTP[S] URL.
    const parsedOrigin = new URL(origin);
    if (!["http:", "https:"].includes(parsedOrigin.protocol)) {
      return null;
    }

    // For http, we cannot use host cookies, so we fall back to the non-host
    // cookie name, if configured as such.
    const httpFallbackCookie =
      definition.deriveHTTPFallbackCookie && cookieName.startsWith("__Host-")
        ? cookieName.slice("__Host-".length)
        : null;

    return createCSRFNamespace({
      name: namespace,
      origin: parsedOrigin.origin,
      cookieNames: [cookieName, httpFallbackCookie].filter(Boolean),
      bootstrapPath: definition.bootstrapPath,
      tokenHeader,
      eager: definition.eager,
    });
  } catch (_) {
    return null;
  }
}

// Convert service settings into the common shape used by the request and
// retry code.
function createCSRFNamespace({
  name,
  origin,
  cookieNames,
  bootstrapPath,
  tokenHeader,
  eager = false,
}) {
  const headers = getCSRFHeaders(name);

  return {
    name,
    origin,
    cookieNames,
    bootstrapPath,
    eager,
    headers: {
      ...headers,
      token: tokenHeader || headers.token,
    },
    errorValue: "csrf_token_invalid",
  };
}

// Generate all headers from the namespace so future namespaces can use the
// same contract without duplicating header constants.
function getCSRFHeaders(namespace) {
  const prefix = `X-${namespace}-CSRF`;
  return {
    token: `${prefix}-Token`,
    error: `${prefix}-Error`,
    retry: `${prefix}-Retry`,
  };
}

// -----------------------------------------------------------------------------
// Request and header helpers
// -----------------------------------------------------------------------------

// Find the namespace whose exact origin matches an HTMX request path.
function getNamespaceForPath(path, namespaces) {
  const origin = getRequestOrigin(path);
  return namespaces.find((namespace) => namespace.origin === origin) || null;
}

// Add only the CSRF header belonging to the request's exact origin.
function setCSRFHeader(headers, path, namespaces) {
  const namespace = getNamespaceForPath(path, namespaces);
  const token = namespace && getNamespaceToken(namespace);

  if (namespace && token) {
    headers[namespace.headers.token] = token;
  }
}

// Remove known CSRF headers that do not belong on this request origin.
function removeForeignCSRFHeaders(headers, path, namespaces) {
  const namespace = getNamespaceForPath(path, namespaces);

  for (const candidate of namespaces) {
    if (candidate !== namespace) {
      delete headers[candidate.headers.token];
      delete headers[candidate.headers.retry];
    }
  }
}

// -----------------------------------------------------------------------------
// Bootstrap and error-recovery helpers
// -----------------------------------------------------------------------------

// Refresh one namespace's CSRF cookies, sharing concurrent refresh requests.
function bootstrapCSRF(namespace) {
  if (!namespace) {
    return Promise.resolve();
  }

  // If no bootstrap promise is currently in progress, make a new one.
  if (!bootstrapPromises.has(namespace.name)) {
    const endpoint = new URL(namespace.bootstrapPath, namespace.origin);
    const promise = fetch(endpoint, {
      method: "GET",
      credentials: "include",
    })
      .then((response) => {
        if (!response.ok) {
          throw new Error(
            `${namespace.name} CSRF bootstrap failed with status ${response.status}`,
          );
        }
      })
      .finally(() => {
        bootstrapPromises.delete(namespace.name);
      });

    bootstrapPromises.set(namespace.name, promise);
  }

  return bootstrapPromises.get(namespace.name);
}

// Identify a recoverable CSRF failure for the request's exact namespace.
function isCSRFError(xhr, path, namespaces) {
  const namespace = getNamespaceForPath(path, namespaces);

  if (!namespace || xhr?.status !== 403) {
    return null;
  }

  if (xhr.getResponseHeader(namespace.headers.error) !== namespace.errorValue) {
    return null;
  }

  return namespace;
}

// Show a user-facing message when a recovered request still cannot be saved.
function showCSRFSaveError(message) {
  if (typeof notyf !== "undefined") {
    notyf.error(message);
  }
}

// -----------------------------------------------------------------------------
// Browser and display helpers
// -----------------------------------------------------------------------------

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

// Return the first readable token cookie for a namespace.
function getNamespaceToken(namespace) {
  return namespace.cookieNames.map(getCookie).find(Boolean) || null;
}
