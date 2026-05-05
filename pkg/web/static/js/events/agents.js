export function initializeAgentModalEvents() {
  document.body.addEventListener("agent-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete agent modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });

  document.body.addEventListener("agent-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit agent modal and reset the form.
    const editAgentModal = bootstrap.Modal.getInstance(document.getElementById("editAgentModal"));
    const addObjectiveModal = bootstrap.Modal.getInstance(document.getElementById("addObjectiveModal"));
    const editObjectiveModal = bootstrap.Modal.getInstance(document.getElementById("editObjectiveModal"));

    if (addObjectiveModal) {
      addObjectiveModal.hide();
      elt.reset();
    }

    if (editObjectiveModal) {
      editObjectiveModal.hide();
      elt.reset();
    }

    if (editAgentModal) {
      editAgentModal.hide();
      elt.reset();
    }

  });
};