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

function reindexElement(parent, idPrefix, newSuffix, newName) {
  const el = parent.querySelector(`[id^="${idPrefix}"]`);
  if (!el) return;
  const newId = `${idPrefix}${newSuffix}`;
  const label = parent.querySelector(`label[for="${el.id}"]`);
  el.id = newId;
  if (newName) el.name = newName;
  if (label) label.setAttribute("for", newId);
}

function reindexMetrics(taskPane, taskIndex) {
  const metricPanes = taskPane.querySelectorAll(".compass-metric-pane");
  metricPanes.forEach((metricPane, mi) => {
    // Update the metric pane ID.
    metricPane.id = `compass-metric-pane-${taskIndex}-${mi}`;

    // Update metric headings following deletion of a metric.
    const heading = metricPane.querySelector("h4.h5");
    if (heading) heading.textContent = `Metric ${mi + 1}`;

    // Update the delete button to point to the correct metric pane.
    const deleteBtn = metricPane.querySelector(".compass-delete-metric");
    if (deleteBtn) {
      deleteBtn.setAttribute("hx-delete", `/v1/compass/metrics?pane=${taskIndex}&metric=${mi}`);
      deleteBtn.setAttribute("hx-target", `#compass-metric-pane-${taskIndex}-${mi}`);
      // Processing the delete button is required to ensure HTMX uses the correct attributes.
      htmx.process(deleteBtn);
    }

    // Update the metric form fields to point to the correct metric.
    reindexElement(metricPane, "compass-metric-name-", `${taskIndex}-${mi}`, `tasks[${taskIndex}].metrics[${mi}].name`);
    reindexElement(metricPane, "compass-metric-desc-", `${taskIndex}-${mi}`, `tasks[${taskIndex}].metrics[${mi}].description`);
    reindexElement(metricPane, "compass-metric-type-", `${taskIndex}-${mi}`, `tasks[${taskIndex}].metrics[${mi}].type`);
  });

  const metricBadge = taskPane.querySelector(".compass-metric-count");
  if (metricBadge) metricBadge.textContent = metricPanes.length;
}

function reindexTasks() {
  const taskPanes = document.querySelectorAll(".compass-task-pane");
  const taskTabs = document.querySelectorAll(".compass-task-nav .nav-link");

  taskPanes.forEach((pane, i) => {
    pane.id = `compass-task-pane-${i}`;
    pane.setAttribute("aria-labelledby", `compass-task-tab-${i}`);

    // Update the task headings to reflect the new task count.
    const heading = pane.querySelector("h3.h4");
    if (heading) heading.textContent = `Task ${i + 1}`;

    // Update the delete button to point to the correct task pane.
    const deleteBtn = pane.querySelector(".compass-delete-task");
    if (deleteBtn) {
      deleteBtn.setAttribute("hx-delete", `/v1/compass/tasks?pane=${i}`);
      deleteBtn.setAttribute("hx-target", `#compass-task-pane-${i}`);
      // Processing the delete button is required to ensure HTMX uses the correct attributes.
      htmx.process(deleteBtn);
    }

    // Update the task form fields to point to the correct task.
    reindexElement(pane, "compass-task-name-", i, `tasks[${i}].name`);
    reindexElement(pane, "compass-task-desc-", i, `tasks[${i}].description`);
    reindexElement(pane, "compass-task-in-",   i, `tasks[${i}].input_type`);
    reindexElement(pane, "compass-task-out-",  i, `tasks[${i}].output_type`);

    reindexMetrics(pane, i);
  });

  // Update the task tabs to point to the correct task pane.
  taskTabs.forEach((tab, i) => {
    tab.id = `compass-task-tab-${i}`;
    tab.setAttribute("data-bs-target", `#compass-task-pane-${i}`);
    tab.setAttribute("aria-controls", `compass-task-pane-${i}`);
  });
}

document.addEventListener("compass-task-deleted", () => {
  reindexTasks();

  // Activate the first remaining task tab if the active one was deleted.
  if (!document.querySelector(".compass-task-pane.show.active")) {
    const firstTab = document.querySelector(".compass-task-nav .nav-link");
    if (firstTab) bootstrap.Tab.getOrCreateInstance(firstTab).show();
  }

  // Check task count and remove the delete button if only 1 task remains.
  if (document.querySelectorAll(".compass-task-pane").length === 1) {
    const deleteButton = document.querySelector(".compass-delete-task");
    if (deleteButton) deleteButton.remove();
  }
});

document.addEventListener("compass-metric-deleted", () => {
  document.querySelectorAll(".compass-task-pane").forEach((taskPane, i) => {
    reindexMetrics(taskPane, i);

    // Check metric count and remove the delete button if only 1 metric remains.
    const metricPanes = taskPane.querySelectorAll(".compass-metric-pane");
    if (metricPanes.length === 1) {
      const deleteButton = metricPanes[0].querySelector(".compass-delete-metric");
      if (deleteButton) deleteButton.remove();
    }
  });
});
