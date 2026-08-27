// Set input modality to text when the context type is changed.
$(document).on("change", "#tc_context_type", function () {
  const hasValue = $(this).val();

  $("#tc_input_modality")
      .val(hasValue ? ["text"] : [])
      .trigger("change");
});