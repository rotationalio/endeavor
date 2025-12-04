export function initializeTestCaseModalEvents() {
  // Reload the table on the test cases management page after a test case
  // is created, deleted, or updated. This will ensure that the table is
  // updated without reloading the entire page. This is necessary because the 
  // task ID is dynamically set on the table element when a task is clicked.
  function reloadTestCasesManagementTable() {
    const testCasesTable = document.getElementById("testCasesTable");
    if (!testCasesTable) return;

    // Get the current task ID from the test cases table element.
    const currentTaskId = testCasesTable.dataset.currentTaskId;

    // Make an ajax request to reload the test cases table for the current task.
    if (currentTaskId) {
      htmx.ajax("GET", `/v1/tasks/${currentTaskId}/testcases?page_size=1000`, "#testCasesTable");
    };
  };

  // Test Case Created Event Listener
  document.body.addEventListener("test-case-created", (e) => {
    const elt = e.detail?.elt;
    // Close the create test case modal and reset the form.
    if (elt.id === "testCaseForm" || elt.id === "testCaseUploadForm") {
      const createTestCaseModal = bootstrap.Modal.getInstance(document.getElementById("createTestCaseModal"));
      createTestCaseModal.hide();
      elt.reset();
    };

    reloadTestCasesManagementTable();
  });

  // Test Case Deleted Event Listener
  document.body.addEventListener("test-case-deleted", (e) => {
    const elt = e.detail?.elt;
    // Close the delete test case modal.
    if (elt.id === "deleteButton") {
      const deleteModal = bootstrap.Modal.getInstance(document.getElementById("deleteModal"));
      deleteModal.hide();
    };

    reloadTestCasesManagementTable();
  });

  // Test Case Updated Event Listener
  document.body.addEventListener("test-case-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit test case modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();

    reloadTestCasesManagementTable();
  });
};