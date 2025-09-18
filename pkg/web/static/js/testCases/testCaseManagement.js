// Store the current task ID.
let currentTaskId = null;

document.addEventListener('htmx:beforeRequest', function (evt) {
  if (evt.detail.pathInfo.requestPath.endsWith('/testcases')) {
    // Update the currentTaskId if the element has a data-task-id attribute.
    const taskId = evt.detail.elt.getAttribute('data-task-id');
    if (taskId) {
      currentTaskId = taskId;

      // Add active class to the selected task.
      const clickedButton = evt.detail.elt;
      const isActive = clickedButton.classList.contains('active');

      if (!isActive) {
        document.querySelectorAll('.list-group-item').forEach(btn => {
          btn.classList.remove('active');
        });

        clickedButton.classList.add('active');
      }
    }

    // Update the task ID in the form.
    const form = document.getElementById('createTestCaseForm');
    if (form && currentTaskId) {
      form.setAttribute('hx-post', `/v1/tasks/${currentTaskId}/testcases`);
      // Process is necessary to ensure the form hx-post attribute is updated.
      htmx.process(form);
    }

    // Update test cases table hx-get attribute to the current task ID.
    const testCasesTable = document.getElementById('testCasesTable');
    if (testCasesTable && currentTaskId) {
      testCasesTable.setAttribute('hx-get', `/v1/tasks/${currentTaskId}/testcases`);
      // Process is necessary to ensure the table hx-get attribute is updated.
      htmx.process(testCasesTable);
    }
  }
});