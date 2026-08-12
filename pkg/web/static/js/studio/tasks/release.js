import { clearFormErrors } from "../../main.js";

export function initializeReleaseModalEvents() {
  document.body.addEventListener("release-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete release modal.
    if (elt?.id === "deleteButton") {
      bootstrap.Modal.getInstance(document.getElementById("deleteModal"))?.hide();
    }
  });

  document.body.addEventListener("release-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deployTaskForm") {
      return;
    }

    // Close the deploy modal after the releases have been created.
    bootstrap.Modal.getInstance(document.getElementById("deployTaskModal"))?.hide();
    elt.reset();
    clearFormErrors(elt);
  });
}
