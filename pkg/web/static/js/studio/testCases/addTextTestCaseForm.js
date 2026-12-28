import "../../ui/mediaPreview.js";

// Display media options after modality is selected and
// show input context form inputs if text is selected as a modality.
$(document).on("change", "#tc_input_modality, #edit_tc_input_modality", function () {
  const modalities = $(this).val() || [];
  const hasSelectedText = modalities.includes("text");
  const hasNotSelectedText = modalities.some(modality => modality !== "text");
  const $modalBody = $(this).closest(".modal-body");
  const $context = $modalBody.find(".tc-input-context");
  const $contextFields = $context.find("[name='context'], [name='context_type']");

  $context.toggleClass("d-none", !hasSelectedText);
  $modalBody.find(".tc-media").toggleClass("d-none", !hasNotSelectedText);
  $context.find(".tc-required-indicator").toggleClass("d-none", !hasSelectedText);
  $contextFields.prop("required", hasSelectedText);

  // Remove stale jquery-validate errors when context fields are no longer required.
  if (!hasSelectedText) {
    const validator = $contextFields.closest("form").data("validator");
    if (validator) {
      validator.resetElements($contextFields);
    } else {
      $contextFields.removeClass("is-invalid");
    }
  }
});
