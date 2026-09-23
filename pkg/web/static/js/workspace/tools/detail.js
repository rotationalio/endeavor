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

// Show Open authorization when window.open was blocked.
function revealOAuthFallback(integrationId, authorizationUrl) {
  const flow = document.querySelector(
    `[data-oauth-flow][data-integration-id="${integrationId}"]`,
  );
  const fallback = flow?.querySelector("[data-oauth-open-fallback]");
  if (!fallback || !authorizationUrl) {
    return;
  }
  fallback.href = authorizationUrl;
  fallback.classList.remove("d-none");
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
    "popup,width=600,height=700",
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
    oauthPopups.delete(integrationId);
    return;
  }

  revealOAuthFallback(integrationId, authorizationUrl);
  oauthPopups.delete(integrationId);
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
