import { formValidation } from "../main.js";

// Use jQuery validate to validate the form.
$(document).ready(function () {
  formValidation("#createExperimentForm");
});

$(document).on("change", ".allTools", function () {
  const isChecked = this.checked;
  $(this)
    .closest(".mcpServerCard")
    .find('.availableTool')
    .prop("checked", isChecked);
});

// Sync "Select All" checkbox when individual tool checkboxes are changed.
// If all tools become checked, check "Select All". If any is unchecked, uncheck "Select All".
$(document).on("change", ".availableTool", function () {
  const $card = $(this).closest(".mcpServerCard");
  const $allToolsCheckbox = $card.find(".allTools");
  const $toolCheckboxes = $card.find(".availableTool");
  
  // Check if all tool checkboxes are currently checked
  const allChecked = $toolCheckboxes.length === $toolCheckboxes.filter(":checked").length;
  
  // Update the "Select All" checkbox to match
  $allToolsCheckbox.prop("checked", allChecked);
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