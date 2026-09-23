import { formValidation } from "../../main.js";

const integrationFormSelectors = [
  "#editIntegrationForm",
  "#integrationOAuthForm",
];

// Integration forms are loaded into modal containers by HTMX, so initialize
// validation when each form enters the document.
htmx.onLoad((content) => {
  integrationFormSelectors.forEach((selector) => {
    const form = content.matches?.(selector)
      ? content
      : content.querySelector?.(selector);

    if (form && !$(form).data("validator")) {
      formValidation(selector);
    }
  });
});

//===========================================================================
// OAuth authorization popup
//
// The provider authorize URL only comes back from POST /v2/oauth/begin.
// Opening a window after that response is usually blocked, so we open
// /oauth/connecting on click and navigate it once the URL is ready.
//===========================================================================

// Connecting windows by integration id. null means the browser blocked it.
const oauthPopups = new Map();

function initializeOauthForm(elt) {
  if (!elt) {
    return null;
  }
  if (elt.matches?.("form[data-initialize-oauth]")) {
    return elt;
  }
  return elt.closest?.("form[data-initialize-oauth]") ?? null;
}

function oauthRequestPath(detail) {
  return detail?.pathInfo?.requestPath || detail?.requestConfig?.path || "";
}

function closeOAuthPopup(integrationId) {
  if (!integrationId) {
    return;
  }
  const popup = oauthPopups.get(integrationId);
  if (popup && !popup.closed) {
    popup.close();
  }
  oauthPopups.delete(integrationId);
}

// Active authorize UI from oauth_status.html (has the provider URL).
function activeOAuthFlow(integrationId) {
  const selector = integrationId
    ? `[data-oauth-flow][data-integration-id="${integrationId}"][data-authorization-url]`
    : "[data-oauth-flow][data-authorization-url]";
  return document.querySelector(selector);
}

// Show Open authorization when the popup was blocked or closed while still
// awaiting, so the user can retry without a full page refresh.
function revealOAuthFallback(integrationId, authorizationUrl) {
  const flow = activeOAuthFlow(integrationId);
  const fallback = flow?.querySelector("[data-oauth-open-fallback]");
  if (!fallback || !authorizationUrl) {
    return;
  }
  fallback.href = authorizationUrl;
  fallback.classList.remove("d-none");
}

// Watch the Connecting window; if it closes while still awaiting, offer the
// same Open authorization link used when popups are blocked.
function watchOAuthPopup(integrationId, popup, authorizationUrl) {
  if (!integrationId || !popup || !authorizationUrl) {
    return;
  }
  const timer = setInterval(() => {
    if (!popup.closed) {
      return;
    }
    clearInterval(timer);
    if (activeOAuthFlow(integrationId)?.querySelector("[data-oauth-awaiting]")) {
      revealOAuthFallback(integrationId, authorizationUrl);
    }
  }, 500);
}

// Open the popup during the click (before the request finishes) so blockers
// do not treat it as an unsolicited window.
document.body.addEventListener("htmx:beforeRequest", (event) => {
  const form = initializeOauthForm(event.detail?.elt);
  if (!form) {
    return;
  }

  const integrationId = form.dataset.integrationId;
  if (!integrationId) {
    return;
  }

  const label = form.querySelector("[data-initialize-oauth-label]");
  if (label && !form.dataset.initializeOauthError) {
    label.textContent = "Connecting";
  }

  closeOAuthPopup(integrationId);
  const popup = window.open(
    "/oauth/connecting",
    `oauth-${integrationId}`,
  );
  oauthPopups.set(integrationId, popup);
});

// After a successful initialize response, send the Connecting window to the
// provider — or show the fallback if the popup never opened.
document.body.addEventListener("oauth-authorization-ready", (event) => {
  const integrationId = event.detail?.integrationId;
  const authorizationUrl = event.detail?.url;
  if (!integrationId || !authorizationUrl) {
    return;
  }

  const popup = oauthPopups.get(integrationId);
  if (popup && !popup.closed) {
    popup.location.href = authorizationUrl;
    watchOAuthPopup(integrationId, popup, authorizationUrl);
    return;
  }

  revealOAuthFallback(integrationId, authorizationUrl);
  oauthPopups.delete(integrationId);
});

// Do not let the integration status poll replace an in-progress authorize UI
// with Authentication needed. Cancel and expiry still retarget the flow root
// directly, so the button can return without a full page refresh.
document.body.addEventListener("htmx:oobBeforeSwap", (event) => {
  const target = event.detail?.target;
  if (!target?.id?.startsWith("integration-oauth-content-")) {
    return;
  }
  const integrationId = target.id.slice("integration-oauth-content-".length);
  if (activeOAuthFlow(integrationId)) {
    event.detail.shouldSwap = false;
  }
});

// Close the popup when cancel or expiry puts Authentication needed back.
// Do not close on every OAuth swap — that shut the window right after open.
document.body.addEventListener("htmx:afterSettle", (event) => {
  const path = oauthRequestPath(event.detail);
  if (!path.includes("/oauth/cancel") && !path.includes("/oauth/status")) {
    return;
  }

  const target = event.detail?.target;
  if (!target?.hasAttribute?.("data-oauth-flow") || target.dataset.authorizationUrl) {
    return;
  }
  closeOAuthPopup(target.dataset.integrationId);
});

// Initialize failed after the popup opened: close it and reset the button text.
document.body.addEventListener("htmx:responseError", (event) => {
  const form = initializeOauthForm(event.detail?.elt);
  const integrationId = form?.dataset?.integrationId;
  if (integrationId) {
    closeOAuthPopup(integrationId);
  }
  const label = form?.querySelector("[data-initialize-oauth-label]");
  if (label && !form?.dataset?.initializeOauthError) {
    label.textContent = "Authentication needed";
  }
});

// Network failure before any response: same cleanup as responseError.
document.body.addEventListener("htmx:sendError", (event) => {
  const form = initializeOauthForm(event.detail?.elt);
  const integrationId = form?.dataset?.integrationId;
  if (integrationId) {
    closeOAuthPopup(integrationId);
  }
  const label = form?.querySelector("[data-initialize-oauth-label]");
  if (label && !form?.dataset?.initializeOauthError) {
    label.textContent = "Authentication needed";
  }
});
