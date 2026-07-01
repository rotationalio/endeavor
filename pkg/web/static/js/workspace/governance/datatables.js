import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelProvidersTable(content) {
  const modelProvidersTableSelector = "#model-providers-table-static";
  const modelProvidersTableOptions = {
    searching: true,
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelProvidersTableSelector, modelProvidersTableOptions);
}

export function initializeGlobalCatalogRulesTable(content) {
  const globalCatalogRulesTableSelector = "#global-catalog-rules-table-static";
  const globalCatalogRulesTableOptions = {
    searching: true,
    order: [[0, "asc"]],
    columnDefs: [
      { orderable: false, targets: [3, 4] },
    ],
  };

  initializeDatatables(content, globalCatalogRulesTableSelector, globalCatalogRulesTableOptions);
}
