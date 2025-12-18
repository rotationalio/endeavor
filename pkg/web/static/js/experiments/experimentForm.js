import { formValidation } from "../main.js";

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

// The edit experiment form will be swapped, so it must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function (event) {
  const editExperimentForm = "#editExperimentForm";
  const $editForm = $(editExperimentForm);
  if ($editForm.length === 0 || !$.contains(event.detail.target, $editForm[0])) {
    return;
  }
  formValidation(editExperimentForm);
});