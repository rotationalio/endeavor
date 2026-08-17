import { initializeDatatables } from "../../ui/datatables.js";
 
export function initializeMediaTable(content) {
  const mediaTableSelector = "#media-table";
  const mediaTableOptions = {
    paging: true,
    searching: true,
    layout: {
      topStart: {
        search: {
          placeholder: "Search media...",
        },
      },
      topEnd: null,
      bottomStart: "pageLength",
      bottomEnd: "paging",
      bottom2Start: "info",
    },
    order: [[0, "asc"]],
  };

  initializeDatatables(content, mediaTableSelector, mediaTableOptions);
}
