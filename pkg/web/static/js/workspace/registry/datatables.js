import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelsTable(content) {
  const modelsTableSelector = "#models-mock-table";
  const modelsTableOptions = {
    paging: true,
    searching: true,
    layout: {
      topStart: {
        search: {
          placeholder: 'Search models...'
        }
      },
      topEnd: null,
      bottomStart: "pageLength",
      bottomEnd: "paging",
      bottom2Start: "info",
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelsTableSelector, modelsTableOptions);
}