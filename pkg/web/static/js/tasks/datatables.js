import { initializeDatatables } from "../ui/datatables.js";

export function initializeTasksTable(content) {
  const tasksTableSelector = "#tasks-table";
  const tasksTableOptions = {
    columnDefs: [
      { width: "500px", targets: 1 },
    ],
    order: [[5, "desc"]],
  };

  initializeDatatables(content, tasksTableSelector, tasksTableOptions);
}