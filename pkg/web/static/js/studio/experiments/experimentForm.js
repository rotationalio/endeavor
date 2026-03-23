import { formValidation } from "../../main.js";
import { initializeTestCasesTable } from "../../testCases/datatables.js";
import { initializeSelect2 } from "../../ui/select2.js";

// Initialize select2 and datatables elements
htmx.onLoad((content) => {
  initializeSelect2(content);
  initializeTestCasesTable(content);
});

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

$(document).on("change", ".allTools", function () {
  const isChecked = this.checked;
  $(this)
    .closest(".mcpServerCard")
    .find(".availableTool")
    .prop("checked", isChecked);
});

// Handle user deselecting an integration in the draft form after previously selecting and saving one.
$(document).on("htmx:configRequest", "#integrations", function (event) {
  const value = event.detail.parameters["available_capabilities.integration"];
  if (!value || value === "") {
    // Prevent the HTMX request and do not display the integration tools card in the UI.
    event.preventDefault();
    $("#integrationCardList").empty();
  }
});

// The edit experiment form will be swapped, so it must be validated once the DOM is settled.
$(document).on("htmx:afterSettle", function (event) {
  const editExperimentForm = "#editExperimentForm";
  const $editForm = $(editExperimentForm);
  if ($editForm.length === 0 || !$.contains(event.detail.target, $editForm[0])) {
    return;
  }
  formValidation(editExperimentForm);
});
