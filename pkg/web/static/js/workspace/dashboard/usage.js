// Editing either date switches the form to a custom range and clears stale validation.
document.body.addEventListener("input", (event) => {
  const control = event.target;
  const form = control.form;
  if (form?.id !== "usageRangeForm" || control.type !== "date") return;

  const preset = form.querySelector('input[name="period"]:checked');
  if (preset) preset.checked = false;
  form.elements.end.setCustomValidity("");
});

// Prepare the query values before it sends the request.
document.body.addEventListener("htmx:configRequest", (event) => {
  const form = event.target;
  if (!form.closest("#usageControls")) return;

  const { parameters } = event.detail;
  // The filter form owns the selects, and the range form includes them via hx-include.
  // Both requests must omit blank IDs so Gin can bind the optional ULIDs.
  if (!parameters.agent_id) delete parameters.agent_id;
  if (!parameters.task_id) delete parameters.task_id;

  // The filter form already submits the confirmed range from its hidden fields.
  if (form.id !== "usageRangeForm") return;

  if (parameters.period) {
    // Delete empty params and let Go calculate the start and end date for preset time periods.
    delete parameters.start;
    delete parameters.end;
    return;
  }

  const { start, end } = form.elements;
  // Validate date inputs when a custom range is applied.
  end.setCustomValidity(
    start.valueAsNumber > end.valueAsNumber
      ? "End date must be on or after the start date."
      : "",
  );
  if (!start.reportValidity() || !end.reportValidity()) {
    event.preventDefault();
    return;
  }

  // Add UTC start and end days.
  parameters.start = start.value + "T00:00:00Z";
  parameters.end = end.value + "T23:59:59.999999999Z";
});
