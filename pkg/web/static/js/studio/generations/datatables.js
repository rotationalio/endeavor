import { initializeDatatables } from "../../ui/datatables.js";

export function initializeGenerationsTable(content) {
  initializeDatatables(content, "#generations-table", {
    columnDefs: [
      { orderable: false, searchable: false, targets: 3 },
    ],
    order: [[0, "asc"]],
  });
}
