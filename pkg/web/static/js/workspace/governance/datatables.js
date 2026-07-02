import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelProvidersTable(content) {
  const modelProvidersTableSelector = "#model-providers-table-static";
  const modelProvidersTableOptions = {
    searching: true,
    layout: {
      topStart: {
        search: {
          placeholder: 'Search providers...'
        }
      },
      topEnd: null
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelProvidersTableSelector, modelProvidersTableOptions);
}
