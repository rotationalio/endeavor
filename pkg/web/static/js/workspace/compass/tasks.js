// Ensure the task names in the left column below Core Agent Tasks sync with the editable task name field.
document.body.addEventListener("input", (e) => {
  const t = e.target;
  if (!(t instanceof HTMLInputElement) || !t.id.startsWith("compass-task-name-")) return;
  const i = t.id.slice("compass-task-name-".length);
  const tab = document.getElementById(`compass-task-tab-${i}`);
  const label = tab?.querySelector(".compass-task-tab-label");
  if (!label) return;
  const v = t.value.trim();
  label.textContent = v || `Task ${Number(i) + 1}`;
});

document.addEventListener("compass-task-deleted", () => {
  // Update the task headings to reflect the new task count.
  document.querySelectorAll(".compass-task-pane").forEach((pane, i) => {
    const heading = pane.querySelector("h3.h4");
    if (heading) heading.textContent = `Task ${i + 1}`;
  });

  // Activate first remaining tab if the active one was deleted
  if (!document.querySelector(".compass-task-pane.show.active")) {
    const firstTab = document.querySelector(".compass-task-nav .nav-link");
    if (firstTab) bootstrap.Tab.getOrCreateInstance(firstTab).show();
  }

  // Check task count and remove delete button if only 1 task remains.
  const taskPanes = document.querySelectorAll(".compass-task-pane");
  if (taskPanes.length === 1) {
    const deleteButton = document.querySelector(".compass-delete-task");
    if (deleteButton) deleteButton.remove();
  }
});

document.addEventListener("compass-metric-deleted", () => {
  document.querySelectorAll(".compass-task-pane").forEach((taskPane) => {
    const metricPanes = taskPane.querySelectorAll(".compass-metric-pane");
    if (metricPanes.length === 0) return;

    // Update the metric headings to reflect the new metric count.
    metricPanes.forEach((metricPane, i) => {
      const heading = metricPane.querySelector("h4.h5");
      if (heading) heading.textContent = `Metric ${i + 1}`;

      // Update the metric count badge.
      const metricCountBadge = taskPane.querySelector(".compass-metric-count");
      if (metricCountBadge) metricCountBadge.textContent = metricPanes.length;

      // Check metric count and remove delete button if only 1 metric remains.
      if (metricPanes.length === 1) {
        const deleteButton = metricPane.querySelector(".compass-delete-metric");
        if (deleteButton) deleteButton.remove();
      }
    });
  });
});