import { clearFormErrors } from "../main.js";

export function initializeTestCaseModalEvents() {
  // Test Case Created Event Listener
  document.body.addEventListener("test_case-created", (e) => {
    const elt = e.detail?.elt;
    // Close the create test case modal and reset the form.
    if (elt.id === "testCaseForm" || elt.id === "testCaseUploadForm" || elt.id === "generationTestCaseForm") {
      const modalID = elt.id === "generationTestCaseForm"
        ? "generationTestCaseModal"
        : "createTestCaseModal";
      const createTestCaseModal = bootstrap.Modal.getInstance(document.getElementById(modalID));
      createTestCaseModal?.hide();
      elt.reset();
      clearFormErrors(elt);
    }
  });

  // Test Case Deleted Event Listener
  document.body.addEventListener("test_case-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete test case modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    }
  });

  // Test Case Updated Event Listener
  document.body.addEventListener("test_case-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit test case modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
    clearFormErrors(elt);
  });
}