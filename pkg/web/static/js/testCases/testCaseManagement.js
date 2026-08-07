import { formValidation, enableSelect2Validation } from "../main.js";
import { initializeSelect2 } from "../ui/select2.js";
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
  initializeSelect2(content);
});

document.getElementById('createTestCaseModal')?.addEventListener('shown.bs.modal', function() {
  initializeSelect2(this);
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
    // Validate the form and manually trigger the request.
    formValidation(formSelector);
    if ($(formSelector).valid()) {
      e.detail.issueRequest();
    }
  }
});

// Enable select2 validation recheck for test case form
enableSelect2Validation("#testCaseForm");