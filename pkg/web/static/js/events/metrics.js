export function initializeMetricModalEvents() {
  document.body.addEventListener("metric-created", (e) => {
    const elt = e.detail?.elt;
    // Close the add metrics modal and reset the form.
    if (elt.id === "addMetricForm") {
      const addMetricsModal = bootstrap.Modal.getInstance(document.getElementById("addMetricsModal"));
      addMetricsModal.hide();
      elt.reset();
    }
  });
};
