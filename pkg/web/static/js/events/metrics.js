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

  document.body.addEventListener("metric-updated", (e) => {
    const elt = e.detail?.elt;
    // Close the edit metric modal and reset the form.
    const editModal = bootstrap.Modal.getInstance(document.getElementById("editModal"));
    editModal.hide();
    elt.reset();
  });
};
