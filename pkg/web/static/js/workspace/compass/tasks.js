document.addEventListener("htmx:configRequest", (e) => {
  if (e.detail.target.id === "tasks-form") {
    const form = e.detail.parameters;
    form.task0 = {
      objectives: form.objectives,
      status: form.status,
      kpis: form.kpis,
      end_users: form.end_users,
    };
  }
});

// Keep the left-rail tab label in sync with the editable task name field.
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