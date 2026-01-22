import { initializeDatatables } from "../ui/datatables.js";

export function initializeMetricsTable(content) {
  const metricsTableSelector = "#metrics-table";
  const metricsTableOptions = {
    order: [[3, "desc"]]
  }

  initializeDatatables(content, metricsTableSelector, metricsTableOptions)
}