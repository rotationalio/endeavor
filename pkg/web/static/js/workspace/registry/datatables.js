import { initializeDatatables } from "../../ui/datatables.js";

export function initializeLLMsTable(content) {
  const llmsTableSelector = "#llms-table";
  const llmsTableOptions = {
    columnDefs: [
      { width: "500px", targets: 2 },
    ],
    order: [[3, "desc"]],
  };

  initializeDatatables(content, llmsTableSelector, llmsTableOptions);
}