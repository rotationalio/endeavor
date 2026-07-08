export function initializeProviderCredentialModalEvents() {
  document.body.addEventListener("provider-credential-created", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "addAPIKeyForm") {
      const addAPIKeyModal = bootstrap.Modal.getInstance(document.getElementById("addAPIKeyModal"));
      addAPIKeyModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("provider-credential-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });
}