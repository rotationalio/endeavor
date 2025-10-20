export function initializeTaskModalEvents() {
  document.body.addEventListener("task-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete task modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });

  document.body.addEventListener("task-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit task modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
  });
};