// Set default datatables options.
const defaultDatatablesOptions = {
  destroy: true, // Destroy the table before initializing it again.
  responsive: true,
  stateSave: true,
  searching: false,
  pageLength: 10,
  lengthMenu: [5, 10, 20, 50, 100],
  layout: {
    topStart: null,
    bottomStart: "pageLength",
    bottomEnd: "paging",
  },
};

export function initializeDatatables(content, tableSelector, options) {
  const mergedOptions = { ...defaultDatatablesOptions, ...options };
  const table =
    content.matches?.(tableSelector) ? content : content.querySelector(tableSelector);
  if (!table) return;

  // Disable DataTables default error message display.
  $.fn.dataTable.ext.errMode = "none";

  // Display a custom error message in the table body if an error occurs.
  handleDatatablesError(table);

  // AppStack’s DataTables binds its resize handler when given a percentage width.
  table.style.width = "100%";
  $(table).DataTable(mergedOptions);
}

// Log a DataTables error message and display a custom error message in the table body.
function handleDatatablesError(table) {
  // Use off to remove any existing event listeners before adding a new one. This is required because
  // destroy (set in the defaultDatatablesOptions) tears down a DataTable instance but doesn't remove event handlers.
  $(table)
    .off("dt-error.dt")
    .on("dt-error.dt", function (e, settings, techNote, message) {
      console.error("Datatable error: ", message);

      const tableEl = settings.nTable;
      const numColumns = $(tableEl).find("thead tr th").length;

      // Use requestAnimationFrame to ensure that the table is fully rendered before displaying the error message.
      requestAnimationFrame(() => {
        let tbody = tableEl.querySelector("tbody");
        if (!tbody) {
          tbody = document.createElement("tbody");
          tableEl.appendChild(tbody);
        }

        // Display a custom error message in the table body.
        tbody.innerHTML = `
        <tr class="text-center">
          <td colspan="${numColumns}">An unexpected error occurred while loading the table data. Please refresh the page and try again. If the problem persists, please contact support.</td>
        </tr>  
        `;
      });
    });
}
