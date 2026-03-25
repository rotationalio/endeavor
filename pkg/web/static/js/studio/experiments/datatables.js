import { initializeDatatables } from "../../ui/datatables.js"

export function initializeExperimentsTable(content) {
  const experimentsTableSelector = "#experiments-table"
  const experimentsTableOptions = {
    order: [[4, "desc"]]
  }

  initializeDatatables(content, experimentsTableSelector, experimentsTableOptions)
}