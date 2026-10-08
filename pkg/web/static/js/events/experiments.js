import { clearFormErrors } from "../main.js";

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

  document.body.addEventListener("experiment-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit experiment modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    if (editModal) {
      editModal.hide();
      elt.reset();
      clearFormErrors(elt);
    }
  });
};
