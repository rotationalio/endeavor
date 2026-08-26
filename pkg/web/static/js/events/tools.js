export function initializeToolModalEvents() {
  document.body.addEventListener("integration-updated", (e) => {
    const elt = e.detail?.elt;
    // Only user-submitted integration changes close the edit modal. Background
    // refreshes use integration-synced and leave any open modal untouched.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal?.hide();
    elt?.reset?.();
  });
};
