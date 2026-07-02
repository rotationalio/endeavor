import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelCatalogTable(content) {
  const modelCatalogTableSelector = "#model-catalog-table";
  const modelCatalogTableOptions = {
    searching: true,
    layout: {
      topStart: {
        search: {
            placeholder: 'Search models...'
            }
      },
      topEnd: null
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelCatalogTableSelector, modelCatalogTableOptions);
}
