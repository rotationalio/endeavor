export function initializeGenerationModalEvents() {
  document.body.addEventListener("generation-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id === "deleteButton") {
      bootstrap.Modal.getInstance(document.getElementById("deleteModal"))?.hide();
    }
  });
}
