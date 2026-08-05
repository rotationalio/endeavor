import { formValidation } from "../main.js";
import { initializeSelect2 } from "../ui/select2.js";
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

document.addEventListener("change", (event) => {
  if (event.target.id !== "taskFilter") return;

  const list = document.getElementById("testCasesList");
  if (!list) return;

  const taskID = event.target.value || list.dataset.defaultTaskId;
  list.dataset.taskId = taskID;
  list.setAttribute("hx-get", `/v2/testcases?task_id=${taskID}&page_size=1000`);
  htmx.process(list);
  htmx.trigger(list, "refresh");
});

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
  initializeSelect2(content, { allowClear: true });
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