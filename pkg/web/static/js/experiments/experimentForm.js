import { formValidation } from "../main.js";

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

document.body.addEventListener("htmx:afterSettle", (e) => {
  formValidation("#editExperimentForm");
});