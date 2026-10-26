export function initializeProviderEvents() {
  document.body.addEventListener("provider-created", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "addProviderForm") {
      const addProviderModal = bootstrap.Modal.getInstance(document.getElementById("addProviderModal"));
      addProviderModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("provider-updated", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "editProviderForm") {
      const editProviderModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
      editProviderModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("provider-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });
}

export function initializeProviderCredentialModalEvents() {
  document.body.addEventListener("provider_credential-created", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "addAPIKeyForm") {
      const addAPIKeyModal = bootstrap.Modal.getInstance(document.getElementById("addAPIKeyModal"));
      addAPIKeyModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("provider_credential-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });
}

document.body.addEventListener("htmx:afterSettle", (event) => {
  event.target.querySelectorAll(".auto-dismiss").forEach((element) => {
    setTimeout(() => element.remove(), 3000);
  });
});