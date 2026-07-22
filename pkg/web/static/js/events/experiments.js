export function initializeExperimentModalEvents() {
  document.body.addEventListener("experiment-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete experiment modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }

    // Refresh the experiments table after an experiment is deleted.
    const experimentsTable = document.getElementById("experimentsTable");
    if (!experimentsTable) return;

    const selectedTaskID = experimentsTable.dataset.selectedTaskID;

    if (selectedTaskID) {
      htmx.ajax("GET", `/v2/tasks/${selectedTaskID}/experiments?page_size=1000`, "#experimentsTable");
    }
  });
};
