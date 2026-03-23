import { initializeExperimentsTable } from "../studio/experiments/datatables.js";
import { formValidation } from "../main.js";
import { initializeMetricsTable } from "../metrics/datatables.js";
import { initializeTestCasesTable } from "../testCases/datatables.js";
import { initializeSelect2 } from "../ui/select2.js";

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
})

const metricForm = "addMetricForm";
const addMetricBttn = document.getElementById("addMetricBttn");
addMetricBttn?.addEventListener("click", () => {
  validateForm(metricForm);
});

const testCaseForm = "createTestCaseForm"
const addTestCaseBttn = document.getElementById("addTestCaseBttn");
addTestCaseBttn?.addEventListener("click", () => {
  validateForm(testCaseForm);
});
