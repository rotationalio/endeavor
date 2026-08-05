import { formValidation } from "../main.js";
import { initializeTestCasesTable } from "./datatables.js";

function syncTestCaseUploadTask() {
  const list = document.getElementById("testCasesList");
  const taskID = list?.dataset.taskId;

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

document.addEventListener("htmx:beforeRequest", (event) => {
  const taskButton = event.detail.elt;
  if (!taskButton?.matches(".test-case-task")) return;

  const list = document.getElementById("testCasesList");
  if (!list) return;

  const taskID = taskButton.dataset.taskId;
  list.dataset.taskId = taskID;
  list.setAttribute("hx-get", `/v2/testcases?task_id=${taskID}&page_size=1000`);
  htmx.process(list);

  document.querySelectorAll(".test-case-task").forEach((button) => {
    button.classList.toggle("active", button === taskButton);
  });

  syncTestCaseUploadTask();
});

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
  syncTestCaseUploadTask();
});

document.body.addEventListener("htmx:afterSettle", () => {
  syncTestCaseUploadTask();

  const createTaskForm = "#createTaskForm";
  if (createTaskForm) {
    formValidation(createTaskForm);
  }

  const testCaseForm = "#testCaseForm";
  if (testCaseForm) {
    formValidation(testCaseForm);
  }
});