import { initializeDatatables } from "../../ui/datatables.js";

export function initializeToolsTable(content) {
  const toolsTableSelector = "#tools-table";
  const toolsTableOptions = {
    order: [[5, "desc"]],
  };

  initializeDatatables(content, toolsTableSelector, toolsTableOptions);
}