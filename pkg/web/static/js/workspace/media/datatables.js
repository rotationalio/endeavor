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
    initComplete: function () {
      updateMediaCount(this.api());
    },
    drawCallback: function () {
      updateMediaCount(this.api());
    },
  };

  initializeDatatables(content, mediaTableSelector, mediaTableOptions);
}

function updateMediaCount(table) {
  const search = document.querySelector("#media-table_wrapper .dt-search");
  if (!search) return;

  let count = search.parentElement.querySelector(".media-table-count");
  if (!count) {
    count = document.createElement("span");
    count.className = "media-table-count badge badge-subtle-secondary";
    search.insertAdjacentElement("afterend", count);
  }

  const files = table.rows({ search: "applied" }).count();
  count.textContent = `${files} ${files === 1 ? "file" : "files"}`;
}
