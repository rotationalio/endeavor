// Set default datatables options.
const defaultDatatablesOptions = {
  destroy: true, // Destroy the table before initializing it again.
  responsive: true,
  searching: false,
  lengthMenu: [5, 10, 20, 50, 100],
  layout: {
    topStart: null,
    bottom: "info",
    bottomStart: "pageLength",
    bottomEnd: "paging",
  }
}

export function initializeDatatables(content, tableSelector, options) {
  const mergedOptions = { ...defaultDatatablesOptions, ...options };
  const table = content.querySelector(tableSelector);
  if (table) {
    new DataTable(table, mergedOptions);
  }
}