import { initializeTestCasesTable } from "../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";
import { initializeExperimentsTable } from "../experiments/datatables.js";
import { initializeMetricsTable } from "../../metrics/datatables.js";
import { formValidation, enableSelect2Validation } from "../../main.js";
import { initializeReleaseModalEvents } from "./release.js";
import { copyToClipboard, toggleIcon } from "../../utils/clipboard.js";
import { initializeMediaDropzone } from "../../workspace/media/index.js";
import { initializeExport } from "./export.js";

initializeReleaseModalEvents();


// Initialize jQuery form validator.
function validateForm(form) {
  formValidation(form);
}

// Initialize select2 and datatables.
htmx.onLoad((content) => {
  initializeExport(content);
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
  if (document.querySelector(addTestCaseForm)) {
    formValidation(addTestCaseForm);
  }

  const editTestCaseForm = "#editTestCaseForm";
  if (document.querySelector(editTestCaseForm)) {
    formValidation(editTestCaseForm);
  }

  const copyEndpointBtn = document.querySelectorAll(".copy-endpoint-btn");
  copyEndpointBtn.forEach((btn) => {
    const endpoint = btn.parentElement?.nextElementSibling;
    const iconEl = btn.querySelector(".copy-endpoint-icon");
    btn.addEventListener("click", () => {
      copyToClipboard(endpoint);
      toggleIcon(iconEl, "fa-copy", "fa-check");
    });
  });
});

document.body.addEventListener("shown.bs.tab", (event) => {
  const tabId = event.target?.id;
  if (tabId !== "task-experimentation-tab" && tabId !== "task-deployment-tab") {
    return;
  }

  const taskDetail = document.getElementById("taskDetail");
  if (taskDetail) {
    taskDetail.dataset.activeTab = tabId === "task-deployment-tab" ? "deployment" : "experimentation";
  }
});

document.body.addEventListener("htmx:configRequest", (e) => {
  // Preserve the active tab after a successful deployment.
  if (e.detail.elt?.id === "taskDetail" && e.detail.elt.dataset.activeTab) {
    e.detail.parameters.tab = e.detail.elt.dataset.activeTab;
  }

  if (e.detail.elt?.id === "uploadMediaButton" || e.detail.elt?.id === "editUploadMediaButton") {
    // Set the name of the upload to the file name
    e.detail.parameters.name = e.detail.elt.files[0].name;
  }
});

enableSelect2Validation("#testCaseForm");
enableSelect2Validation("#editTestCaseForm");

document.body.addEventListener("htmx:confirm", (e) => {
  const isTestCasePost = e.detail.path.includes("/v2/testcases") && e.detail.verb === "post";
  const isTestCasePut = e.detail.path.includes("/v2/testcases") && e.detail.verb === "put";
  if (!isTestCasePost && !isTestCasePut) {
    return;
  }

  const eltId = e.detail.elt?.id;
  if (
    eltId !== "addTestCaseBtn" &&
    eltId !== "testCaseForm" &&
    eltId !== "editTestCaseBtn" &&
    eltId !== "editTestCaseForm"
  ) {
    return;
  }

  e.preventDefault();

  const form =
    e.detail.elt?.tagName === "FORM"
      ? e.detail.elt
      : e.detail.elt?.form || e.detail.elt?.closest("form");
  if (form) {
    const formSelector = `#${form.id}`;
    formValidation(formSelector);
    if ($(formSelector).valid()) {
      e.detail.issueRequest();
    }
  }
});

initializeMediaDropzone();
