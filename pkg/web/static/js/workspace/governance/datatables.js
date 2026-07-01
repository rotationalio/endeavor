import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelProvidersTable(content) {
  const modelProvidersTableSelector = "#model-providers-table-static";
  const modelProvidersTableOptions = {
    searching: true,
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelProvidersTableSelector, modelProvidersTableOptions);
}
