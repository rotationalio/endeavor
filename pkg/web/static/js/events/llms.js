export function initializeLLMModalEvents() {
  document.body.addEventListener("llm-created", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "createLLMForm") {
      const createLLMModal = bootstrap.Modal.getInstance(document.getElementById("addLLMModal"));
      createLLMModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("llm-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });

  document.body.addEventListener("llm-updated", (e) => {
    const elt = e.detail?.elt;
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
  });
};