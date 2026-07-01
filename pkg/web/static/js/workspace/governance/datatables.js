import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelProvidersTable(content) {
  const modelProvidersTableSelector = "#model-providers-table";
  const modelProvidersTableOptions = {
    columnDefs: [
      { orderable: false, targets: -1 },
    ],
  };

  initializeDatatables(content, modelProvidersTableSelector, modelProvidersTableOptions);
}
