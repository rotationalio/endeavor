import { testCasesTableOptions } from "../studio/testCases/datatables.js";
import { mediaTableOptions } from "../workspace/media/datatables.js";
import { modelCatalogTableOptions } from "../workspace/providers/datatables.js";

const defaultDatatablesOptions = {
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

const tables = {
  "#tasks-table": {
    columnDefs: [{ width: "450px", targets: 1 }],
    order: [[3, "desc"]],
  },
  "#experiments-table": { order: [[4, "desc"]] },
  "#generations-table": { order: [[0, "asc"]] },
  "#metrics-table": {
    columnDefs: [{ width: "500px", targets: 1 }],
    order: [[3, "desc"]],
  },
  "#testCases-table": testCasesTableOptions,
  "#media-table": mediaTableOptions,
  "#model-catalog-table": modelCatalogTableOptions,
  "#provider-credential-table": { order: [[0, "asc"]] },
  "#model-providers-table": {
    searching: true,
    layout: {
      ...defaultDatatablesOptions.layout,
      topStart: { search: { placeholder: "Search providers..." } },
      topEnd: null,
    },
    order: [[0, "asc"]],
  },
  "#global-catalog-rules-table-static": {
    searching: true,
    layout: {
      topStart: { search: { placeholder: "Search rules..." } },
      topEnd: null,
    },
    order: [[0, "asc"]],
  },
  "#models-table": {
    paging: true,
    searching: true,
    layout: {
      topStart: { search: { placeholder: "Search models..." } },
      topEnd: null,
      bottomStart: "pageLength",
      bottomEnd: "paging",
      bottom2Start: "info",
    },
    order: [[0, "asc"]],
  },
  "#team-table": {
    order: [[0, "asc"]],
    language: {
      emptyTable: "No team members have been added. Click Add User above to get started!",
    },
  },
  "#tools-table": { order: [[4, "desc"]] },
};

const tableSelector = Object.keys(tables).join(", ");

htmx.onLoad((content) => {
  if (content.matches?.(tableSelector)) initializeTable(content);
  content.querySelectorAll(tableSelector).forEach(initializeTable);
});

function initializeTable(table) {
  if ($.fn.dataTable.isDataTable(table)) return;

  // DataTables mutates its options, so give each HTMX replacement a fresh copy.
  const options = $.extend(true, {}, {
    ...defaultDatatablesOptions,
    ...tables[`#${table.id}`],
  });

  // Actions is normally last. Match the heading so it stays unsortable if columns move.
  const actions = Array.from(table.tHead.rows[0].cells).findIndex(
    (cell) => cell.textContent.trim() === "Actions",
  );
  if (actions !== -1) {
    options.columnDefs = [{ targets: actions, orderable: false }, ...(options.columnDefs ?? [])];
    // Ignore saved sorts from before Actions was disabled.
    options.stateLoadParams = (_settings, state) => {
      if (!state.order?.length) return;
      state.order = state.order.filter(([column]) => column !== actions);
      if (!state.order.length) state.order = options.order;
    };
  }

  // Disable DataTables default error message display.
  $.fn.dataTable.ext.errMode = "none";

  // Display a custom error message in the table body if an error occurs.
  handleDatatablesError(table);

  // AppStack’s DataTables binds its resize handler when given a percentage width.
  table.style.width = "100%";
  $(table).DataTable(options);
}

// Log a DataTables error message and display a custom error message in the table body.
function handleDatatablesError(table) {
  $(table).on("dt-error.dt", function (e, settings, techNote, message) {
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
