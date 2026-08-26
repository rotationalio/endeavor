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

};
