import { initializeTestCasesTable } from "../../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";
import { initializeExperimentsTable } from "../experiments/datatables.js";
import { initializeMetricsTable } from "../../metrics/datatables.js";
import { formValidation } from "../../main.js";


function syncTestCaseUploadTask() {
  const taskID = document.getElementById("testCases")?.dataset.taskId;

  document.querySelectorAll("[data-test-case-upload]").forEach((form) => {
    form.dataset.taskId = taskID ?? "";

    let input = form.querySelector("input[name='task_id']");
    if (taskID) {
      input ??= form.appendChild(Object.assign(document.createElement("input"), {
        type: "hidden",
        name: "task_id",
      }));
      input.value = taskID;
    } else {
      input?.remove();
    }
  });
}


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
  syncTestCaseUploadTask();
});

document.body.addEventListener("htmx:afterSettle", () => {
  syncTestCaseUploadTask();

  const editTaskForm = "#editTaskForm";
  if (editTaskForm) {
    formValidation(editTaskForm);
  }

  const addMetricForm = "#addMetricForm";
  if (addMetricForm) {
    formValidation(addMetricForm);
  }

  const addTestCaseForm = "#testCaseForm";
  if (addTestCaseForm) {
    formValidation(addTestCaseForm);
  }
});
