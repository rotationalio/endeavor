// checkAndToggle evaluates whether all required fields in the given form are
// non-empty and sets the submit button's disabled state accordingly.
function checkAndToggle(formId, btnId) {
  const form = document.getElementById(formId);
  const btn = document.getElementById(btnId);
  if (!form || !btn) return;
  btn.disabled = !form.checkValidity();
}

// toggleSaveButtonDisabledState sets the Save Test Cases or Save Experiments button
// to the disabled state until all generations have been displayed in the UI.
function toggleSaveButtonDisabledState(formId, btnId, tabsClass, sidebarStatusId) {
  const form = document.getElementById(formId);
  const saveBtn = document.getElementById(btnId);

  if (!form || !saveBtn) return;

  const isGenerating = 
  document.querySelector(`${tabsClass}[disabled]`) !== null ||
  document.querySelector(`[id^="${sidebarStatusId}"]:not(.d-none)`) !== null;
  saveBtn.disabled = isGenerating || !form.checkValidity();
}

// --------------------------------------------------------------------------------
// Step initialization — Run validity check when a new step settles into the DOM.
// --------------------------------------------------------------------------------

document.body.addEventListener("htmx:afterSettle", (event) => {
  if (event.detail?.target?.id !== "compass-content") return;
  const content = document.getElementById("compass-content");
  const step = parseInt(content?.dataset.stepIndex, 10);
  if (isNaN(step)) return;

  if (step === 1) {
    // Defer to the next tick so any other settle handlers finish first,
    // ensuring all form fields have their final values before checking validity.
    setTimeout(() => checkAndToggle("create-agent-form", "create-agent-submit"), 0);
  }

  if (step === 2) {
    checkAndToggle("compass-tasks-form", "compass-tasks-submit");
  }

  if (step === 3) {
    toggleSaveButtonDisabledState(
      "compass-testcases-form",
      "compass-testcases-submit",
      ".test-case-tab",
      "compass-testcase-sidebar-status-"
    );
  }

  if (step === 4) {
    toggleSaveButtonDisabledState(
      "compass-experiments-form",
      "compass-experiments-submit",
      ".experiment-tab",
      "compass-experiment-sidebar-status-"
    );
  }
});

// Re-check validity after each per-task pane loads its generated content.
// Test cases and experiments are loaded into result containers via HTMX, so
// htmx:afterSettle on those containers is used rather than the top-level swap.
document.body.addEventListener("htmx:afterSettle", (event) => {
  const targetId = event.detail?.target?.id ?? "";

  if (targetId.startsWith("compass-testcase-results-")) {
    toggleSaveButtonDisabledState("compass-testcases-form", "compass-testcases-submit", ".test-case-tab", "compass-testcase-sidebar-status-");
  }

  if (
    targetId.startsWith("compass-experiment-results-") ||
    targetId.startsWith("compass-experiment-llm-options-")
  ) {
    toggleSaveButtonDisabledState("compass-experiments-form", "compass-experiments-submit", ".experiment-tab", "compass-experiment-sidebar-status-");
  }
});



// -----------------------------------------------------------------------------
// Input / change delegation — Re-check on every edit across all steps.
// -----------------------------------------------------------------------------

document.body.addEventListener("input", (event) => {
  if (event.target.closest("#create-agent-form")) {
    checkAndToggle("create-agent-form", "create-agent-submit");
  }
  if (event.target.closest("#compass-tasks-form")) {
    checkAndToggle("compass-tasks-form", "compass-tasks-submit");
  }
  if (event.target.closest("#compass-testcases-form")) {
    toggleSaveButtonDisabledState(
      "compass-testcases-form",
      "compass-testcases-submit",
      ".test-case-tab",
      "compass-testcase-sidebar-status-"
    );
  }
  if (event.target.closest("#compass-experiments-form")) {
    toggleSaveButtonDisabledState(
      "compass-experiments-form",
      "compass-experiments-submit",
      ".experiment-tab",
      "compass-experiment-sidebar-status-"
    );
  }
});

// Select elements fire "change", not "input", so they need a separate listener.
document.body.addEventListener("change", (event) => {
  if (event.target.closest("#compass-experiments-form")) {
    toggleSaveButtonDisabledState(
      "compass-experiments-form",
      "compass-experiments-submit",
      ".experiment-tab",
      "compass-experiment-sidebar-status-"
    );
  }
});

// -----------------------------------------------------------------------------
// Tasks and Metrics generation loading indicator.
// -----------------------------------------------------------------------------

document.body.addEventListener("htmx:beforeRequest", (event) => {
  if (event.target.id === "tasks-form") {
    document.getElementById("compass-content")?.classList.add("compass-loading");
    document.getElementById("tasks-loading")?.classList.remove("d-none");
    return;
  }

  if (
    event.target.closest("#compass-testcases-form") &&
    event.target.id !== "compass-testcases-form"
  ) {
    toggleSaveButtonDisabledState(
      "compass-testcases-form",
      "compass-testcases-submit",
      ".test-case-tab",
      "compass-testcase-sidebar-status-"
    );
  }

  if (
    event.target.closest("#compass-experiments-form") &&
    event.target.id !== "compass-experiments-form"
  ) {
    toggleSaveButtonDisabledState(
      "compass-experiments-form",
      "compass-experiments-submit",
      ".experiment-tab",
      "compass-experiment-sidebar-status-"
    );
  }
});
