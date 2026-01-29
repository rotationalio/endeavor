import { initializeDatatables } from "../ui/datatables.js";

export function initializeMetricsTable(content) {
  const metricsTableSelector = "#metrics-table";
  const metricsTableOptions = {
    columnDefs: [
      { width: "500px", targets: 1 },
    ],
    order: [[3, "desc"]],
  };

  initializeDatatables(content, metricsTableSelector, metricsTableOptions);
}