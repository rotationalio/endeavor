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
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
  });
};