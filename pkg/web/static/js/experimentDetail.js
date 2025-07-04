import { formValidation, initializeRepeater, initializeSelect2, smartWizard } from "./main.js";

document.addEventListener("htmx:afterSettle", (e) => {
  const formID = "#addTaskForm";

  // Validate add task form.
  formValidation(formID);

  // Initialize form stepper.
  smartWizard(formID, [2]);

  // Initialize select2 for dropdown styling and repeater for dynamic form fields.
  initializeSelect2();
  initializeRepeater();
}) 