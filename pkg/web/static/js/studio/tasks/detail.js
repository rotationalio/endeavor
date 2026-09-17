import { initializeTestCasesTable } from "../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";
import { initializeExperimentsTable } from "../experiments/datatables.js";
import { initializeMetricsTable } from "../../metrics/datatables.js";
import { formValidation, enableSelect2Validation } from "../../main.js";
import { initializeReleaseModalEvents } from "./release.js";
import { copyToClipboard, toggleIcon } from "../../utils/clipboard.js";
import { initializeMediaDropzone } from "../../workspace/media/index.js";
import { setCSRFHeader } from "../../security/csrf.js";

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
initializeMediaDropzone();

document.body.addEventListener("click", async (event) => {
  const button = event.target.closest("#exportExperimentsButton");
  if (!button) return;

  const form = document.getElementById("experiment-export-form");
  const experimentIDs = new FormData(form).getAll("experiment_ids[]");

  button.disabled = true;

  const headers = { "Content-Type": "application/json" };
  setCSRFHeader(headers);
  const response = await fetch("/v2/experiments/horizon/export", {
    method: "POST",
    credentials: "include",
    headers,
    body: JSON.stringify({ experiment_ids: experimentIDs }),
  });

  if (!response.ok) {
    throw new Error(`Export failed with status ${response.status}`);
  }

    const download = document.createElement("a");
    download.href = URL.createObjectURL(await response.blob());
    download.download = response.headers.get("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "") || "horizon-export.zip";
    download.click();
    URL.revokeObjectURL(download.href);
});

document.body.addEventListener("click", async (event) => {
  const button = event.target.closest("#exportReleasesButton");
  if (!button) return;

  const form = document.getElementById("release-export-form");
  const releaseIDs = new FormData(form).getAll("release_ids[]");

  button.disabled = true;

  const headers = { "Content-Type": "application/json" };
  setCSRFHeader(headers);
  const response = await fetch("/v2/releases/horizon/export", {
    method: "POST",
    credentials: "include",
    headers,
    body: JSON.stringify({ release_ids: releaseIDs }),
  });

  if (!response.ok) {
    throw new Error(`Export failed with status ${response.status}`);
  }

  const download = document.createElement("a");
  download.href = URL.createObjectURL(await response.blob());
  download.download = response.headers.get("Content-Disposition")?.split("filename=")[1]?.replaceAll('"', "") || "release-horizon-export.zip";
  download.click();
  URL.revokeObjectURL(download.href);
});

document.body.addEventListener("click", () => {
  const exportExperimentsButton = document.getElementById("exportExperimentsButton");
  if (!exportExperimentsButton) return;

  exportExperimentsButton.disabled = !document.querySelector(
    ".experiment-export-checkbox:checked",
  );
});

document.body.addEventListener("click", () => {
  const exportReleasesButton = document.getElementById("exportReleasesButton");
  if (!exportReleasesButton) return;

  exportReleasesButton.disabled = !document.querySelector(
    ".release-export-checkbox:checked",
  );
});