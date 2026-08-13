import { initializeTestCasesTable } from "../../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";
import { initializeExperimentsTable } from "../experiments/datatables.js";
import { initializeMetricsTable } from "../../metrics/datatables.js";
import { formValidation, enableSelect2Validation } from "../../main.js";
import { initializeReleaseModalEvents } from "./release.js";

initializeReleaseModalEvents();


// Initialize jQuery form validator.
function validateForm(form) {
  formValidation(form);
}

// Initialize select2 and datatables.
htmx.onLoad((content) => {
  initializeSelect2(content);
  initializeExperimentsTable(content);
  initializeTestCasesTable(content);
  initializeMetricsTable(content);
});

document.body.addEventListener("htmx:afterSettle", () => {
  const editTaskForm = "#editTaskForm";
  if (document.querySelector(editTaskForm)) {
    formValidation(editTaskForm);
  }

  const addMetricForm = "#addMetricForm";
  if (document.querySelector(addMetricForm)) {
    formValidation(addMetricForm);
  }

  const addTestCaseForm = "#testCaseForm";
  if (addTestCaseForm) {
    formValidation(addTestCaseForm);
  }
});

// jQuery Validate only re-checks a field on native focus/blur/keyup/click events, none of
// which Select2 surfaces on the underlying element. Without this, the context-type required
// error can only be evaluated on submit and never clears after a valid selection.
enableSelect2Validation("#testCaseForm");
