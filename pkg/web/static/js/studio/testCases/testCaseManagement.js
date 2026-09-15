import { formValidation, enableSelect2Validation } from "../../main.js";
import { initializeSelect2 } from "../../ui/select2.js";
import { initializeMediaDropzone } from "../../workspace/media/index.js";
import { initializeTestCasesTable } from "./datatables.js";

function activeTestCaseTaskID() {
  return (
    document.querySelector(".test-case-task.active")?.dataset.taskId ||
    document.getElementById("testCasesList")?.dataset.taskId ||
    document.getElementById("testCases")?.dataset.taskId ||
    ""
  );
}

function syncTestCaseTaskID(taskID) {
  const id = taskID || activeTestCaseTaskID();
  if (!id) return;

  document.querySelectorAll('#testCaseForm input[name="task_id"], #testCaseUploadForm input[name="task_id"]').forEach((input) => {
    input.value = id;
  });
}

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

  syncTestCaseTaskID(taskID);
});

htmx.onLoad((content) => {
  initializeTestCasesTable(content);
  initializeSelect2(content, { allowClear: true });
});

document.getElementById("createTestCaseModal")?.addEventListener("shown.bs.modal", function () {
  initializeSelect2(this, { allowClear: true });
  syncTestCaseTaskID();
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

document.body.addEventListener("htmx:confirm", (e) => {
  // Check the request and id to ensure prevent default is only run when the create task or test case form is submitted.
  const isTestCasePost = e.detail.path.includes("/v2/testcases") && e.detail.verb === "post";
  const isTaskPost = e.detail.path.includes("/v2/tasks") && e.detail.verb === "post";
  if (!isTestCasePost && !isTaskPost) {
    return;
  }

  if (e.detail.elt?.id !== "createTaskBtn" && e.detail.elt?.id !== "addTestCaseBtn") return;

  e.preventDefault();

  // Find the form that contains the submit button.
  const form = e.detail.elt.closest('form');
  if (form) {
    const formSelector = `#${form.id}`;
    formValidation(formSelector);
    if ($(formSelector).valid()) {
      e.detail.issueRequest();
    }
  }
});

document.body.addEventListener("htmx:configRequest", (e) => {
  if (e.detail.elt?.id === "uploadMediaButton" || e.detail.elt?.id === "editUploadMediaButton") {
    // Set the name of the upload to the file name
    e.detail.parameters.name = e.detail.elt.files[0].name;
  }
});


enableSelect2Validation("#testCaseForm");
initializeMediaDropzone();
