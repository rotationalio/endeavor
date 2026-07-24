import { formValidation } from "../main.js";
import { initializeSelect2 } from "../ui/select2.js";
import { initializeTestCasesTable } from "./datatables.js";

// Store the current task ID.
let currentTaskId = null;
let currentInputType = null;

document.addEventListener('htmx:beforeRequest', function (evt) {
  // Update the currentTaskId if the element has a data-task-id attribute.
  const taskId = evt.detail.elt.getAttribute('data-task-id');
  if (taskId) {
    currentTaskId = taskId;

    const testCasesTable = document.getElementById('testCasesTable');
    if (testCasesTable) {
      testCasesTable.dataset.currentTaskId = taskId;
    }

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

  // Update the input type if the element has a data-input-type attribute.
  const inputType = evt.detail.elt.getAttribute('data-input-type');
  if (inputType) {
    currentInputType = inputType;
  }

  // Update the task ID in the form.
  const form = document.getElementById('testCaseForm');
  if (form && currentTaskId) {
    form.setAttribute('hx-post', `/v1/tasks/${currentTaskId}/testcases`);
    // Process is necessary to ensure the form hx-post attribute is updated.
    htmx.process(form);
  }

  // Update the input type in the form.
  const inputTypeField = document.getElementById('input_type');
  if (inputTypeField && currentInputType) {
    inputTypeField.value = currentInputType;
    inputTypeField.placeholder = currentInputType;
    // Process is necessary to ensure the input type field is updated.
    htmx.process(inputTypeField);
  }

  // Update placeholder based on input type.
  const inputContextField = document.getElementById('input_context');
  if (inputContextField && currentInputType) {
    if (currentInputType === 'application/json') {
      inputContextField.placeholder = '{ "question": "What is the company\'s remote work policy?" }';
    } else {
      inputContextField.placeholder = 'What is the company\'s remote work policy?';
    }
  }

  // Update help text based on input type.
  const inputHelpText = document.getElementById('input_help_text');
  if (inputHelpText && currentInputType) {
    if (currentInputType === 'application/json') {
      inputHelpText.textContent = 'Enter a valid JSON object';
    } else {
      inputHelpText.textContent = 'Enter a plain text string';
    }
  }
});

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
  initializeSelect2(content, { allowClear: true });
})

document.body.addEventListener("htmx:afterSettle", () => {
  const createTaskForm = "#createTaskForm";
  if (createTaskForm) {
    formValidation(createTaskForm);
  }

  const testCaseForm = "#testCaseForm";
  if (testCaseForm) {
    formValidation(testCaseForm);
  }
});