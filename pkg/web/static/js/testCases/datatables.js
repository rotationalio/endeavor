import { initializeDatatables } from "../ui/datatables.js";

export function initializeTestCasesTable(content) {
  const testCasesTableSelector = "#testCases-table";
  const testCasesTableOptions = {
    order: [[3, "desc"]]
  }

  initializeDatatables(content, testCasesTableSelector, testCasesTableOptions)
}