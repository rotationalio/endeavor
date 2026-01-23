import { formValidation, initializeSelect2 } from "../main.js";

$(document).ready(function () {
  const formID = '#createTaskForm';
  // Validate create task form.
  formValidation(formID);
  initializeSelect2();
});

