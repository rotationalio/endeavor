import { formValidation } from "../main.js";
import { initializeSelect2 } from "../ui/select2.js";

$(document).ready(function () {
  const formID = '#createTaskForm';
  // Validate create task form.
  formValidation(formID);
});

htmx.onLoad((content) => {
  initializeSelect2(content);
});


