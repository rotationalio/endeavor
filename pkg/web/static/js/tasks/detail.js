import { formValidation, initializeSelect2 } from "../main.js";

// Initialize jQuery form validator and select2 for the modal forms.
function validateForm(form) {
  formValidation(form);
  initializeSelect2();
}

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

document.body.addEventListener("htmx:afterRequest", (e) => {
  // Initialize the experiments table.
  if (e.detail.requestConfig.verb === "get" && e.detail.target.id === "experiments") {
    new DataTable("#experiments-table", {
      destroy: true, // Destroy the table before initializing it again.
      responsive: true,
      searching: false,
      lengthMenu: [5, 10, 20, 50, 100],
      order: [[3, "desc"]],
      layout: {
        topStart: null,
        bottom: "info",
        bottomStart: "pageLength",
        bottomEnd: "paging",
      },
    })
  }

  // Initialize the test cases table.
  if (e.detail.requestConfig.verb === "get" && e.detail.target.id === "testCases") {
    new DataTable("#testCases-table", {
      destroy: true, // Destroy the table before initializing it again.
      // responsive: true,
      searching: false,
      lengthMenu: [5, 10, 20, 50, 100],
      order: [[2, "desc"]],
      layout: {
        topStart: null,
        bottom: "info",
        bottomStart: "pageLength",
        bottomEnd: "paging",
      },
    })
  }

  // Reset forms after successful submission. Bootstrap doesn't reset forms by default,
  // so it must be done manually since the page won't be refreshed after test cases are added.
  if ((e.detail.target.id === metricForm || e.detail.target.id === testCaseForm) && e.detail.successful) {
    e.detail.target.reset();
  }
});