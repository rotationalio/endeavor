import { initializeDatatables } from "../../ui/datatables.js";

export function initializeTestCasesTable(content) {
  const testCasesTableSelector = "#testCases-table";
  const testCasesTableOptions = {
    columnDefs: [
      { width: "600px", targets: 2 },
    ],
    order: [[0, "asc"]],
  };

  initializeDatatables(content, testCasesTableSelector, testCasesTableOptions);
}