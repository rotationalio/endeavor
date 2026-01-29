import { initializeDatatables } from "../ui/datatables.js";

export function initializeTestCasesTable(content) {
  const testCasesTableSelector = "#testCases-table";
  const testCasesTableOptions = {
    columnDefs: [
      { width: "600px", targets: 1 },
    ],
    order: [[3, "desc"]],
  };

  initializeDatatables(content, testCasesTableSelector, testCasesTableOptions);
}