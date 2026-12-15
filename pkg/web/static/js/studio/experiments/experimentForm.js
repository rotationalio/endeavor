import { formValidation, enableSelect2Validation } from "../../main.js";
import { initializeTestCasesTable } from "../testCases/datatables.js";
import "../testCases/testCaseSelect.js";
import { initializeSelect2 } from "../../ui/select2.js";

// For debouncing the prompt preview refresh.
const PROMPT_PREVIEW_DEBOUNCE_MS = 1000;
const EXPERIMENT_CREATED_ALERT_DISMISS_MS = 5000;
const FORM_SAVED_INDICATOR_TIMEOUT_MS = 5000;
const EXPERIMENT_FORMS = ["#overviewForm", "#modalityForm", "#modelForm", "#promptsForm"];
let promptPreviewRefreshTimer;
let formSavedIndicatorTimer;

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

document.addEventListener("DOMContentLoaded", () => {
  dismissExperimentCreatedAlert();
});

// Handle user selecting/deselecting the "all tools" checkbox in the draft form.
$(document).on("change", ".allTools", function () {
  const isChecked = this.checked;
  $(this).closest(".mcpServerCard").find(".availableTool").prop("checked", isChecked);
});

// --------------------------------------------------------------------------------
// HTMX Event Listeners
// --------------------------------------------------------------------------------

// The experiment forms will be swapped, so they must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function (event) {
  EXPERIMENT_FORMS.forEach(formSelector => {
    const $form = $(formSelector);
    if ($form.length > 0 && $.contains(event.detail.target, $form[0])) {
      formValidation(formSelector);
    }
  });
});

document.body.addEventListener("htmx:confirm", (e) => {
  // Check the request and id to ensure prevent default is only run when the form is submitted.
  if (!(e.detail.path?.startsWith("/v2/experiments/") && e.detail.verb === "put")) {
    return;
  }

  if (e.detail.elt?.id !== "runExperimentBtn") return;

  e.preventDefault();

  // Validate all experiment forms to ensure error messages appear.
  EXPERIMENT_FORMS.forEach(formSelector => formValidation(formSelector));

  // Check if all forms are valid
  const allValid = EXPERIMENT_FORMS.every(formSelector => $(formSelector).valid());

  if (allValid) {
    // Submit the request if all forms are valid. htmx:confirm requires a manual trigger.
    e.detail.issueRequest();
  }
});

// Enable select2 validation recheck for experiment forms
EXPERIMENT_FORMS.forEach(formSelector => {
  enableSelect2Validation(formSelector);
});

$(document).on("htmx:configRequest", function (evt) {
  const elt = evt.detail?.elt;
  const p = evt.detail.parameters;
  const integration = p["available_capabilities.integration"];
  if (!elt) return;

  // Blocks prompt-preview POSTs that have no test case (e.g. clearing the dropdown).
  if (elt.id === "promptPreviewSelect") {
    const id = (elt.value || "").trim();
    if (!id) {
      evt.preventDefault();
      return;
    }
    // Set the render path for the selected test case.
    evt.detail.path = `/v2/testcases/${id}/render`;
  }

  // Handle user deselecting an integration in the draft form after previously selecting and saving one.
  if (elt.id === "integrations") {
    if (!integration || integration === "") {
      // Prevent the HTMX request and do not display the integration tools card in the UI.
      evt.preventDefault();
      $("#integrationCardList").empty();
    }
  }

  // Capabilities PUT expects application/json (body set in beforeRequest).
  if (elt.id === "toolsForm" || elt.closest?.("#toolsForm")) {
    evt.detail.headers["Content-Type"] = "application/json";
  }
});

// Intercept xhr.send and pass the array JSON as a root array is expected in the payload.
$(document).on("htmx:beforeRequest", function (evt) {
  const elt = evt.detail?.elt;
  const form = elt?.id === "toolsForm" ? elt : elt?.closest?.("#toolsForm");
  if (!form) return;

  const capabilities = Array.from(form.querySelectorAll(".availableTool:checked")).map((cb) => ({
    type: cb.dataset.capabilityType,
    id: cb.value,
  }));
  const body = JSON.stringify(capabilities);

  // Save the browser send (bound to this xhr), then replace it so HTMX's later
  // xhr.send(...) call uses the correct body.
  const xhr = evt.detail.xhr;
  const send = xhr.send.bind(xhr);
  xhr.send = () => send(body);
});

// The modality and model selects are required, and htmx validates required fields before a
// PATCH is sent, so clearing one would block the request. htmx reads evt.detail.errors after
// htmx:configRequest fires, so when one of these selects is empty this handler removes its
// validation error and sends an explicit empty value. The server parses "" as no value,
// which clears the field.
const CLEARABLE_SELECTS = {
  modalityForm: ["#input_modality", "#output_modality"],
  modelForm: ["#model_id"],
};

document.body.addEventListener("htmx:configRequest", function (evt) {
  const form = evt.detail.elt?.closest?.("#modalityForm, #modelForm");
  if (!form) return;

  (CLEARABLE_SELECTS[form.id] || []).forEach(function (selector) {
    const select = form.querySelector(selector);
    if (!select) return;

    const empty = select.multiple ? select.selectedOptions.length === 0 : select.value === "";
    if (!empty) return;

    evt.detail.parameters.set(select.name, "");

    const errors = evt.detail.errors || [];
    for (let i = errors.length - 1; i >= 0; i--) {
      if (errors[i].elt === select) errors.splice(i, 1);
    }
  });
});

// After the form is saved, update the saved indicator.
$(document).on("experiment-updated", function (event) {
  const elt = $("#formSavedIndicator");
  const now = new Date().toLocaleTimeString({
    'hour': '2-digit',
    'minute': '2-digit',
    'hour12': false,
  });
  elt.html("<i class='fas fa-fw fa-check-circle text-success'></i> Experiment saved!");

  clearTimeout(formSavedIndicatorTimer);
  formSavedIndicatorTimer = setTimeout(() => {
    elt.html(`Last saved: ${now}`);
  }, FORM_SAVED_INDICATOR_TIMEOUT_MS);

  $("#model-options").attr(
    "data-capabilities",
    $("#toolsForm .availableTool:checked").length > 0 ? "tools" : ""
  );
});

// The model list is filtered by modality and tools. If the saved model is no longer in the
// list, the select falls back to its blank option. Save that blank selection so the stored
// model and its parameters are cleared, instead of silently keeping a model the user can't see.
let modelBeforeOptionsSwap = "";

document.body.addEventListener("htmx:beforeSwap", function (evt) {
  if (evt.detail.elt?.id !== "model-options") return;
  modelBeforeOptionsSwap = document.getElementById("model_id")?.value || "";
});

document.body.addEventListener("htmx:afterSettle", function (evt) {
  if (evt.detail.elt?.id !== "model-options") return;
  const select = document.getElementById("model_id");
  const previous = modelBeforeOptionsSwap;
  modelBeforeOptionsSwap = "";

  if (previous && select && select.value === "") {
    htmx.trigger(document.getElementById("modelForm"), "change");
  }
});

// Handle enabled/disabled parameters. If a parameter is disabled, it should be omitted
// from the payload so the value is cleared.
$(document).on("change", ".param-enable", function () {
  const tag = this.dataset.paramTag;
  const input = document.getElementById(`parameters.${tag}`);
  if (!input) return;
  input.disabled = !this.checked;
});

/* 
If any parameter toggle is on, drop the bare "parameters" key so nested parameters.*
can build the object. If none are on, leave the hidden input alone so form-json
sends {}. 
FormData.set("parameters", "{}") should not be used because it encodes a JSON string and
breaks Experiment.ParameterValues() on the server.
*/
document.body.addEventListener("htmx:configRequest", (evt) => {
  const elt = evt.detail.elt;
  if (!elt) return;

  const includeAttrValue = elt.getAttribute?.("hx-include") || "";

  // Run Experiment is outside #modelForm but hx-includes it; check include as well
  // as closest(), or cleanup is skipped and the Run payload keeps a bad parameters key.
  const form =
    elt.closest?.("#modelForm") ||
    (includeAttrValue.includes("#modelForm") ? document.getElementById("modelForm") : null);
  if (!form) return;

  const toggles = form.querySelectorAll(".param-enable");
  const paramsEnabled = Array.from(toggles).some((cb) => cb.checked);
  if (paramsEnabled) {
    evt.detail.parameters.delete("parameters");
  }
});

function runExperimentErrorElements() {
  const wrapper = document.getElementById("runExperimentError");
  const target = wrapper?.querySelector("[data-error]");
  if (!wrapper || !target) return null;
  return { wrapper, target };
}

function showRunExperimentError(message) {
  const els = runExperimentErrorElements();
  if (!els) return;

  els.wrapper.classList.remove("d-none");
  els.target.textContent = message;
}

function clearRunExperimentError() {
  const els = runExperimentErrorElements();
  if (!els) return;

  els.wrapper.classList.add("d-none");
  els.target.replaceChildren();
}

// Hide the error alert message wrapper instead of using Bootstrap's data-bs-dismiss which removes the
// alert node and prevents it from appearing again on a later run failure.
document.body.addEventListener("click", (e) => {
  if (e.target?.closest?.("#runExperimentErrorClose")) {
    clearRunExperimentError();
  }
});

// Ensure toast errors are not also displayed if an error alert message is displayed inside the form.
document.body.addEventListener("htmx:responseError", (e) => {
    if (e.detail.elt?.id !== "runExperimentBtn") return;

    const status = e.detail.xhr?.status;
    if (status !== 422) return;

    e.preventDefault();

    let error;
    try {
      error = JSON.parse(e.detail.xhr.responseText);
    } catch (err) {
      console.error("Failed to parse experiment run error response:", err);
      showRunExperimentError("An unknown error occurred");
      return;
    }

    showRunExperimentError(error?.error || "An unknown error occurred");
  },
  // Capture phase so preventDefault runs before main.js's bubble htmx:responseError
 // listener, which would otherwise display a toast when e.defaultPrevented is still false.
  true,
);

document.body.addEventListener("htmx:beforeRequest", (e) => {
  if (e.detail.elt?.id === "runExperimentBtn") {
    clearRunExperimentError();
  }
});

// Schema upload drag-and-drop for input and output schema dropzones.
function initSchemaDropzones() {
  document.querySelectorAll("[data-schema-dropzone]").forEach((dropzone) => {
    if (dropzone.dataset.bound === "true") return;
    dropzone.dataset.bound = "true";

    const fileInput = document.getElementById(dropzone.dataset.schemaFile);
    if (!fileInput) return;

    ["dragenter", "dragover"].forEach((evt) => {
      dropzone.addEventListener(evt, (e) => {
        e.preventDefault();
        e.stopPropagation();
        dropzone.classList.add("file-dropzone-active");
      });
    });

    ["dragleave", "drop"].forEach((evt) => {
      dropzone.addEventListener(evt, (e) => {
        e.preventDefault();
        e.stopPropagation();
        dropzone.classList.remove("file-dropzone-active");
      });
    });

    dropzone.addEventListener("drop", (e) => {
      const files = e.dataTransfer?.files;
      if (!files || files.length === 0) return;
      fileInput.files = files;
      fileInput.dispatchEvent(new Event("change", { bubbles: true }));
    });
  });
}

document.addEventListener("DOMContentLoaded", initSchemaDropzones);
document.body.addEventListener("htmx:afterSwap", initSchemaDropzones);

// Keep keyboard focus in the schema slot when HTMX swaps in the upload control.
document.body.addEventListener("htmx:beforeSwap", (event) => {
  const { shouldSwap, target } = event.detail;
  const focused = document.activeElement;
  if (!shouldSwap || !focused?.matches("[data-schema-remove]") || !target.contains(focused)) return;

  target.addEventListener("htmx:afterSwap", () => {
    target.querySelector('input[type="file"]')?.focus();
  }, { once: true });
});
