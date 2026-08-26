export function initializeToolModalEvents() {
  document.body.addEventListener("integration-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete modal after a list-page deletion. Detail-page
    // deletions use the server redirect instead.
    if (elt?.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal?.hide();
    }
  });

  document.body.addEventListener("integration-updated", (e) => {
    const elt = e.detail?.elt;
    // Only user-submitted integration changes close the edit modal. Background
    // refreshes use integration-synced and leave any open modal untouched.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal?.hide();
    elt?.reset?.();
  });

  // Keep the OAuth client form aligned with the registration mode selected in
  // the dynamically loaded edit modal. The client ID stays enabled for None
  // so an empty credentials object is submitted to select DCR.
  document.body.addEventListener("change", (e) => {
    const clientType = e.target.closest?.("[data-oauth-client-type]");
    if (!clientType) {
      return;
    }

    const form = clientType.closest("form");
    const clientFields = form?.querySelector("[data-oauth-client-fields]");
    const clientID = form?.querySelector("[data-oauth-client-id]");
    const clientSecretGroup = form?.querySelector("[data-oauth-client-secret]");
    const clientSecret = form?.querySelector("[name='credentials.clientSecret']");
    if (!form || !clientFields || !clientID || !clientSecretGroup || !clientSecret) {
      return;
    }

    const hasClient = clientType.value !== "none";
    const confidential = clientType.value === "confidential";
    clientFields.classList.toggle("d-none", !hasClient);
    clientID.disabled = false;
    clientID.required = hasClient;
    clientSecretGroup.classList.toggle("d-none", !confidential);
    clientSecret.disabled = !confidential;
    clientSecret.required = confidential;
  });
};
