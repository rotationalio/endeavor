const integrationRefreshReloadDelayMs = 5000;

function isIntegrationRefreshHtmxRequest(detail) {
  const xhr = detail?.xhr;
  if (!xhr || xhr.status < 200 || xhr.status >= 300) {
    return false;
  }
  const path = String(detail?.requestConfig?.path ?? "");
  const url = String(xhr.responseURL ?? "");
  const pathHit = path.includes("/v2/integrations/") && path.includes("/refresh");
  const urlHit = url.includes("/v2/integrations/") && url.includes("/refresh");
  return pathHit || urlHit;
}

export function initializeToolModalEvents() {
  document.body.addEventListener("htmx:afterRequest", (e) => {
    if (!isIntegrationRefreshHtmxRequest(e.detail)) {
      return;
    }
    setTimeout(() => window.htmx?.trigger(document.body, "integration-updated"), integrationRefreshReloadDelayMs);
  });

  document.body.addEventListener("integration-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete integration modal.
    if (elt?.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal?.hide();
    }
  });

  document.body.addEventListener("integration-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit integration modal and reset the form (when opened from HTMX).
    // Refresh and other HX-Trigger paths fire this event without a modal instance or form elt.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal?.hide();
    elt?.reset?.();
  });
};
