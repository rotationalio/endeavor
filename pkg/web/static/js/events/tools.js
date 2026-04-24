export function scheduleIntegrationDetailRefreshAfterRequest(e, timeout) {
  if (!e.detail?.successful) return;
  if (!timeout) return;
  setTimeout(() => window.htmx?.trigger(document.body, "integration-updated"), timeout);
}
window.scheduleIntegrationDetailRefreshAfterRequest = scheduleIntegrationDetailRefreshAfterRequest;

export function initializeToolModalEvents() {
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
