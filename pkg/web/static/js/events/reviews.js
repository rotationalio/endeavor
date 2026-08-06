export function initializeReviewModalEvents() {
  document.body.addEventListener("review-created", (e) => {
    const elt = e.detail?.elt;
    if (elt.id === "addReviewerForm") {
      const addReviewerModal = bootstrap.Modal.getInstance(document.getElementById("addReviewerModal"));
      addReviewerModal.hide();
      elt.reset();
    }
  });

  document.body.addEventListener("review-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deleteButton") return;

    const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
    deleteModal?.hide();
  });
};