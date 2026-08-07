import { clearFormErrors } from "../main.js";

export function initializeTaskModalEvents() {
  document.body.addEventListener("task-created", (e) => {
    const elt = e.detail?.elt;
    // Close the create task modal and reset the form.
    if (elt.id === "createTaskForm") {
      const createTaskModal = bootstrap.Modal.getInstance(document.getElementById("createTaskModal"));
      createTaskModal.hide();
      elt.reset();
      clearFormErrors(elt);
    }
  });

  document.body.addEventListener("task-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit task modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
    clearFormErrors(elt);
  });

  document.body.addEventListener("task-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete task modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });

  document.body.addEventListener("task_version-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete task version modal.
    if (elt?.id === "deleteButton") {
      bootstrap.Modal.getInstance(document.getElementById("deleteModal"))?.hide();
    }
  });

  document.body.addEventListener("task_version-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deployTaskForm") {
      return;
    }

    // Close the deploy modal after the version and deployments have been created.
    bootstrap.Modal.getInstance(document.getElementById("deployTaskModal"))?.hide();
    elt.reset();
    clearFormErrors(elt);
  });
};