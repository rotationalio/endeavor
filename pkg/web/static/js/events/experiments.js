export function initializeExperimentModalEvents() {
  document.body.addEventListener("experiment-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete experiment modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });
};