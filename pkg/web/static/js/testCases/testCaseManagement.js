import { formValidation } from "../main.js";
import { initializeTestCasesTable } from "./datatables.js";

document.addEventListener("htmx:beforeRequest", (event) => {
  const taskButton = event.detail.elt;
  if (!taskButton?.matches(".test-case-task")) return;

  const taskID = taskButton.dataset.taskId;
  if (!taskID) return;

  const list = document.getElementById("testCasesList");
  if (list) {
    list.dataset.taskId = taskID;
    list.setAttribute("hx-get", `/v2/tasks/${taskID}/testcases?page_size=1000`);
    htmx.process(list);
  }

  document.querySelectorAll(".test-case-task").forEach((button) => {
    button.classList.toggle("active", button === taskButton);
  });
});

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
});

document.body.addEventListener("htmx:afterSettle", () => {
  const createTaskForm = "#createTaskForm";
  if (document.querySelector(createTaskForm)) {
    formValidation(createTaskForm);
  }

  const testCaseForm = "#testCaseForm";
  if (document.querySelector(testCaseForm)) {
    formValidation(testCaseForm);
  }

  const testCaseUploadForm = "#testCaseUploadForm";
  if (document.querySelector(testCaseUploadForm)) {
    formValidation(testCaseUploadForm);
  }
});
