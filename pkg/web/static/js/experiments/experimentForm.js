import { formValidation } from "../main.js";

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

// The edit experiment form will be swapped, so it must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function() {
  formValidation("#editExperimentForm");
});