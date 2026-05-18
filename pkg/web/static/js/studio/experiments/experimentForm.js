import { formValidation } from "../../main.js";
import { initializeTestCasesTable } from "../../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";

// For debouncing the prompt preview refresh.
const PROMPT_PREVIEW_DEBOUNCE_MS = 1000;
let promptPreviewRefreshTimer;

// Preview test-case dropdown: only on when both prompts have text; off and cleared otherwise.
function syncExperimentPromptPreviewSelect() {
  const system = document.getElementById("prompts_system");
  const task = document.getElementById("prompts_task");
  const select = document.getElementById("promptPreviewSelect");
  if (!system || !task || !select) return;

  const ok = Boolean(system.value.trim() && task.value.trim());
  const $sel = $(select);
  const wasDisabled = select.disabled;
  const nowDisabled = !ok;

  select.disabled = nowDisabled;
  $sel.prop("disabled", nowDisabled);

  if (!ok) {
    clearTimeout(promptPreviewRefreshTimer);
    select.value = "";
    if ($sel.hasClass("select2-hidden-accessible")) {
      $sel.trigger("change");
    }
  }

  // Select2 is initialized on the disabled control; toggling the native disabled alone does not
  // refresh the widget. Re-init only when the disabled flag actually changes and Select2 exists.
  if (wasDisabled !== nowDisabled && $sel.hasClass("select2-hidden-accessible")) {
    const mount = document.getElementById("promptPreviewSelectMount");
    if (mount) {
      initializeSelect2(mount);
    }
  }
}

// Trigger the prompt preview refresh if the select is ready.
function triggerPromptPreviewIfReady() {
  const sel = document.getElementById("promptPreviewSelect");
  if (!sel || sel.disabled || !sel.value.trim() || typeof htmx === "undefined") {
    return;
  }
  htmx.trigger(sel, "promptPreviewRefresh");
}

// Schedule a debounced prompt preview refresh.
function scheduleDebouncedPromptPreview() {
  clearTimeout(promptPreviewRefreshTimer);
  promptPreviewRefreshTimer = setTimeout(() => {
    triggerPromptPreviewIfReady();
  }, PROMPT_PREVIEW_DEBOUNCE_MS);
}

// Initialize select2 and datatables elements
htmx.onLoad((content) => {
  initializeSelect2(content);
  const mount = document.getElementById("promptPreviewSelectMount");
  syncExperimentPromptPreviewSelect();
  if (mount) {
    initializeSelect2(mount);
  }
  initializeTestCasesTable(content);
});

// Typing: sync the dropdown immediately; debounce preview refresh only when a test case is already selected.
$(document).on("input", "#prompts_system, #prompts_task", function () {
  syncExperimentPromptPreviewSelect();
  const sel = document.getElementById("promptPreviewSelect");
  if (!sel || sel.disabled || !sel.value.trim()) {
    return;
  }
  scheduleDebouncedPromptPreview();
});

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

// Handle user selecting/deselecting the "all tools" checkbox in the draft form.
$(document).on("change", ".allTools", function () {
  const isChecked = this.checked;
  $(this).closest(".mcpServerCard").find(".availableTool").prop("checked", isChecked);
});

// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

// The edit experiment form will be swapped, so it must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function (event) {
  const editExperimentForm = "#editExperimentForm";
  const $editForm = $(editExperimentForm);
  if ($editForm.length === 0 || !$.contains(event.detail.target, $editForm[0])) {
    return;
  }
  formValidation(editExperimentForm);
});

$(document).on("htmx:configRequest", function (evt) {
  const elt = evt.detail?.elt;
  const p = evt.detail.parameters;
  const integration = p["available_capabilities.integration"];
  if (!elt) return;

  // Blocks prompt-preview POSTs that have no test case (e.g. clearing the dropdown).
  if (elt.id === "promptPreviewSelect") {
    const fromParams =
      p == null
        ? ""
        : String(
          typeof p.get === "function"
            ? p.get("testcase_id") ?? ""
            : p["testcase_id"] ?? ""
        ).trim();
    if (fromParams || (elt.value || "").trim()) return;
    evt.preventDefault();
  }

  // Handle user deselecting an integration in the draft form after previously selecting and saving one.
  if (elt.id === "integrations") {
    if (!integration || integration === "" || integration === "none") {
      // Prevent the HTMX request and do not display the integration tools card in the UI.
      evt.preventDefault();
      $("#integrationCardList").empty();
    }
  }

  // Remove the "none" MCP server option from the params so that an error will not be returned.
  // The "none" value is listed in the HTML because select2 will not display the option if a value isn't set.
  if (evt.detail.target.id === "editExperimentForm" || evt.detail.target.id === "createExperimentForm") {
    if (integration === "none") {
      delete p["available_capabilities.integration"];
    }
  }
});
