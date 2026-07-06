import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelCatalogTable(content) {
  const modelCatalogTableSelector = "#model-catalog-table";
  const modelCatalogTableOptions = {
    searching: true,
    layout: {
      topStart: [
        {
          search: {
            placeholder: 'Search models...'
          }
        },
        () => {
          // Relocate the actions block (defined in the template) into the DataTables
          // top-start layout cell so it sits immediately to the right of the search box.
          const actions = document.getElementById('model-catalog-actions');
          if (actions) {
            actions.classList.remove('d-none');
            return actions;
          }
          return document.createElement('div');
        }
      ],
      topEnd: null
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, modelCatalogTableSelector, modelCatalogTableOptions);
}

let hideBlockedModels = false;
const modelCatalogTable = document.getElementById('model-catalog-table');

// Exclude rows marked as blocked (opacity-50) from the filtered result set when hiding.
DataTable.ext.search.push((settings, _data, dataIndex) => {
  if (settings.nTable !== modelCatalogTable) return true;
  if (!hideBlockedModels) return true;
  const row = settings.aoData[dataIndex]?.nTr;
  return row && !row.classList.contains('opacity-50');
});

document.getElementById('hideBlockedButton').addEventListener('click', () => {
  const hideBlockedButton = document.getElementById('hideBlockedButton');
  if (!modelCatalogTable || !hideBlockedButton) return;

  hideBlockedModels = !hideBlockedModels;
  new DataTable.Api(modelCatalogTable).draw();
  hideBlockedButton.textContent = hideBlockedModels ? 'Show Blocked' : 'Hide Blocked';
});