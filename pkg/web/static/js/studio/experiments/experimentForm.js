import { formValidation } from "../../main.js";
import { initializeTestCasesTable } from "../../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";

// For debouncing the prompt preview refresh.
const PROMPT_PREVIEW_DEBOUNCE_MS = 1000;
const EXPERIMENT_CREATED_ALERT_DISMISS_MS = 5000;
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
      initializeSelect2(mount, { allowClear: true });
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
  initializeSelect2(content, { allowClear: true });
  const mount = document.getElementById("promptPreviewSelectMount");
  syncExperimentPromptPreviewSelect();
  if (mount) {
    initializeSelect2(mount, { allowClear: true });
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

// Hide the experiment-created alert and strip ?created=1 so reloads do not show it again.
function dismissExperimentCreatedAlert() {
  const banner = document.getElementById("experiment-created-alert");
  if (!banner) {
    return;
  }

  setTimeout(() => {
    banner.classList.add("d-none");
    banner.setAttribute("aria-hidden", "true");
    try {
      window.history.replaceState(null, "", window.location.pathname);
    } catch (e) {
      // ignore
    }
  }, EXPERIMENT_CREATED_ALERT_DISMISS_MS);
}

// Handle user selecting/deselecting the "all tools" checkbox in the draft form.
$(document).on("change", ".allTools", function () {
  const isChecked = this.checked;
  $(this).closest(".mcpServerCard").find(".availableTool").prop("checked", isChecked);
});

// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

// Show "Saving..." indicator when autosave starts
document.body.addEventListener("htmx:beforeRequest", (evt) => {
  if (evt.detail.elt.id === "experimentForm") {
    const indicator = document.getElementById("saveIndicator");
    if (indicator) {
      indicator.innerHTML = '<div class="d-flex align-items-center gap-2"><i class="fas fa-circle-notch fa-spin text-primary"></i><span class="fw-semibold">Saving...</span></div>';
      indicator.style.display = "block";
    }
  }
});

// Show "Saved" when backend confirms update, then hide after 5 seconds
document.body.addEventListener("experiment-updated", () => {
  const indicator = document.getElementById("saveIndicator");
  if (indicator) {
    indicator.innerHTML = '<div class="d-flex align-items-center gap-2"><i class="fas fa-check text-success"></i><span class="fw-semibold text-success">Saved</span></div>';
    
    setTimeout(() => {
      indicator.style.display = "none";
    }, 5000);
  }
});

// The experiment form will be swapped, so it must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function (event) {
  const experimentForm = "#experimentForm";
  const $experimentForm = $(experimentForm);
  if ($experimentForm.length === 0 || !$.contains(event.detail.target, $experimentForm[0])) {
    return;
  }
  formValidation(experimentForm);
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
    if (!integration || integration === "") {
      // Prevent the HTMX request and do not display the integration tools card in the UI.
      evt.preventDefault();
      $("#integrationCardList").empty();
    }
  }
});
