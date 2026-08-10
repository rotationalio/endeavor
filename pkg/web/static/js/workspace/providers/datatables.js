import { initializeDatatables } from "../../ui/datatables.js";

export function initializeModelCatalogTable(content) {
  const tableId = "model-catalog-table";
  const tableSelector = `#${tableId}`;

  // Toggle state kept at module scope so it survives HTMX refreshes of the table.
  let hideBlockedModels = false;

  const modelCatalogTableOptions = {
    paging: true,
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
      topEnd: null,
      bottomStart: "pageLength",
      bottomEnd: "paging",
      bottom2Start: "info",
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, tableSelector, modelCatalogTableOptions);

  const table = content.querySelector(tableSelector);
  if (!table) return;

  // API instance for this table only. This negates any global searching we may need to do.
  const datatableApi = new DataTable.Api(table);

  // Instance-scoped fixed search: when hiding is on, drop rows marked blocked (blocked-model).
  datatableApi.search.fixed("hideBlocked", (_searchStr, _data, rowIndex) => {
    if (!hideBlockedModels) return true;
    const tableRow = datatableApi.row(rowIndex).node();
    return tableRow && !tableRow.classList.contains("blocked-model");
  });

  // Bind the toggle button here so it re-binds to the current button on every HTMX refresh.
  const hideBlockedButton = content.querySelector("#hideBlockedButton");
  if (hideBlockedButton) {
    const hideBlockedLabel = hideBlockedButton.querySelector("span");
    const hideBlockedIcon = hideBlockedButton.querySelector("i");

    const renderHideBlockedButton = () => {
      if (hideBlockedLabel) {
        hideBlockedLabel.textContent = hideBlockedModels ? "Show Blocked" : "Hide Blocked";
      }
      if (hideBlockedIcon) {
        hideBlockedIcon.classList.toggle("fa-eye-slash", !hideBlockedModels);
        hideBlockedIcon.classList.toggle("fa-eye", hideBlockedModels);
      }
    };

    hideBlockedButton.addEventListener("click", () => {
      hideBlockedModels = !hideBlockedModels;
      renderHideBlockedButton();
      // The .draw() is used to update the rows that need to be shown and hidden. 
      // It is just invoked here so it's triggered when the button is clicked.
      datatableApi.draw();
    });
  }
}

export function initializeProviderCredentialListTable(content) {
  const tableSelector = "#provider-credential-table";
  const providerCredentialTableOptions = {
    // Sort by name in ascending order.
    order: [[0, "asc"]],
  }

  initializeDatatables(content, tableSelector, providerCredentialTableOptions);
}