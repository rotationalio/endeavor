import { initializeDatatables } from "../../ui/datatables.js";
import { bindTruncateToggles } from "../../utils/text.js";

const TABLE_SELECTOR = "#testCases-table";
const TOGGLE_SELECTOR = "[data-tc-versions-toggle]";
const VIEW_LABEL = "View All Versions";
const HIDE_LABEL = "Hide All Versions";

export function initializeTestCasesTable(content) {
  const testCasesTableOptions = {
    // Responsive uses row.child() for its own details; that conflicts with version history.
    responsive: false,
    columnDefs: [
      { orderable: false, searchable: false, targets: [4] },
      { width: "600px", targets: 2 },
    ],
    order: [[0, "asc"]],
  };

  initializeDatatables(content, TABLE_SELECTOR, testCasesTableOptions);
}

function testCasesDataTable() {
  const tableEl = document.querySelector(TABLE_SELECTOR);
  if (!tableEl || typeof $ === "undefined") return null;
  if (!$.fn.dataTable?.isDataTable(tableEl)) return null;
  return $(tableEl).DataTable();
}

function viewButtonForPanel(panelId) {
  if (!panelId) return null;
  return document.querySelector(
    `${TOGGLE_SELECTOR}[aria-controls="${CSS.escape(panelId)}"]`,
  );
}

function setToggleExpanded(viewBtn, expanded) {
  viewBtn.classList.toggle("is-expanded", expanded);
  viewBtn.setAttribute("aria-expanded", String(expanded));
  const label = viewBtn.querySelector(".tc-versions-label");
  if (label) label.textContent = expanded ? HIDE_LABEL : VIEW_LABEL;
}

function setToggleLoading(viewBtn, loading) {
  viewBtn.setAttribute("aria-busy", String(loading));
  viewBtn.disabled = loading;
}

function attachVersionRows(viewBtn, mount) {
  const dt = testCasesDataTable();
  const tr = viewBtn.closest("tr");
  if (!dt || !tr) return false;

  const rows = [...mount.querySelectorAll("tr.tc-versions-row")];
  if (!rows.length) return false;

  // Pass real <tr> nodes so DataTables keeps parent column alignment (not a colspan cell).
  dt.row(tr).child(rows).show();
  bindTruncateToggles(document.querySelector(TABLE_SELECTOR));
  return true;
}

function toggleVersions(viewBtn) {
  const dt = testCasesDataTable();
  const tr = viewBtn.closest("tr");
  if (!dt || !tr) return;

  const row = dt.row(tr);
  if (row.child.isShown()) {
    row.child.hide();
    setToggleExpanded(viewBtn, false);
    return;
  }

  row.child.show();
  setToggleExpanded(viewBtn, true);
}

// After the first load, hx-trigger="click once" will not fire again — toggle locally.
document.body.addEventListener("click", (event) => {
  const viewBtn = event.target.closest(TOGGLE_SELECTOR);
  if (!viewBtn) return;

  if (viewBtn.dataset.loaded === "true") {
    event.preventDefault();
    toggleVersions(viewBtn);
    return;
  }

  setToggleLoading(viewBtn, true);
});

document.body.addEventListener("htmx:afterSwap", (event) => {
  const mount = event.detail?.target;
  if (!mount?.id?.startsWith("tc-versions-")) return;

  const viewBtn = viewButtonForPanel(mount.id);
  if (!viewBtn) return;

  const attached = attachVersionRows(viewBtn, mount);
  setToggleLoading(viewBtn, false);

  if (!attached) return;

  viewBtn.dataset.loaded = "true";
  setToggleExpanded(viewBtn, true);
});

document.body.addEventListener("htmx:responseError", (event) => {
  const elt = event.detail?.elt;
  if (!elt?.matches?.(TOGGLE_SELECTOR)) return;
  setToggleLoading(elt, false);
});

document.body.addEventListener("htmx:sendError", (event) => {
  const elt = event.detail?.elt;
  if (!elt?.matches?.(TOGGLE_SELECTOR)) return;
  setToggleLoading(elt, false);
});
