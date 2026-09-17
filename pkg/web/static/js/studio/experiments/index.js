import { initializeExperimentsTable } from "./datatables.js";
import { initializeExport } from "../tasks/export.js";

let selectedTaskID = null;

document.addEventListener('htmx:beforeRequest', (e) => {
  const clickedTaskButton = e.detail.elt;
  const taskID = clickedTaskButton.getAttribute("data-task-id");

  if (!clickedTaskButton || !taskID) return;
  selectedTaskID = taskID;

  // Set the selected task ID on the experiments table as a dataset attribute.
  const experimentsTable = document.getElementById("experimentsTable");
  if (experimentsTable) {
    experimentsTable.dataset.selectedTaskID = taskID;
  }

  // Check if the clicked task button is already active.
  const isActive = clickedTaskButton.classList.contains("active");

  // Remove the active class from all task buttons.
  if (!isActive) {
    document.querySelectorAll(".list-group-item").forEach(btn => {
      btn.classList.remove("active");
    });

    // Set active class on the clicked task button.
    clickedTaskButton.classList.add("active");
  }
});

htmx.onLoad((content) => {
  initializeExport(content);
  initializeExperimentsTable(content);
})