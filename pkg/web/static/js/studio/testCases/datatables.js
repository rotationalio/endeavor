import { initializeDatatables } from "../../ui/datatables.js";
import { bindTruncateToggles } from "../../utils/text.js";

const TABLE_SELECTOR = "#testCases-table";
const TOGGLE_SELECTOR = "[data-tc-versions-toggle]";
const VIEW_LABEL = "View All Versions";
const HIDE_LABEL = "Hide All Versions";
const PARENT_COLUMNS = 5;

// WeakMap is used to remember which table rows belong to each "View All Versions" button.
// After the button is moved into its own full-width child row, closest("tr") no longer
// finds the parent test case row, so we look the relationships up here.
// DataTables destroys and rebuilds the table, so WeakMap makes it so that
//  the old button/row nodes can be garbage-collected without having to clear them manually.
const parentTableRowByToggle = new WeakMap();
const versionToggleTableRowByToggle = new WeakMap();
const versionTableRowsByToggle = new WeakMap();

export function initializeTestCasesTable(content) {
  const testCasesTableOptions = {
    responsive: false,   // Responsive uses row.child() which would cause a conflict with how versions are displayed.
    columnDefs: [
      { orderable: false, searchable: false, targets: [4] },
      { width: "600px", targets: 2 },
    ],
    order: [[0, "asc"]],
  };

  initializeDatatables(content, TABLE_SELECTOR, testCasesTableOptions);
  moveVersionTogglesUnderParentRows(content);
}

// Get the DataTables API for the test cases table.
function testCasesDataTable() {
  const tableEl = document.querySelector(TABLE_SELECTOR);
  if (!tableEl || typeof DataTable === "undefined") return null;
  if (!DataTable.isDataTable(tableEl)) return null;
  return new DataTable.Api(tableEl);
}

function viewButtonForPanel(panelId) {
  if (!panelId) return null;
  return document.querySelector(
    `${TOGGLE_SELECTOR}[aria-controls="${panelId}"]`,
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

// Creates a full-width table row that holds the "View All Versions" button.
// One cell spans all parent columns so the button sits under the whole test case row
// instead of only under the Name column.
function createVersionToggleTableRow(viewBtn) {
  const panelId = viewBtn.getAttribute("aria-controls");
  const staging =
    (panelId && document.getElementById(panelId)?.closest(".tc-versions-staging")) ||
    null;

  const tableRow = document.createElement("tr");
  tableRow.className = "tc-versions-control";

  const tableCell = document.createElement("td");
  tableCell.colSpan = PARENT_COLUMNS;
  tableCell.append(viewBtn);
  if (staging) tableCell.append(staging);
  tableRow.append(tableCell);
  return tableRow;
}

// Move the show/hide versions toggle into a DataTables child row under its parent 
// so it appears below the full test case row.
function moveVersionTogglesUnderParentRows(content) {
  const table =
    content.matches?.(TABLE_SELECTOR) ? content : content.querySelector(TABLE_SELECTOR);
  if (!table || typeof DataTable === "undefined" || !DataTable.isDataTable(table)) {
    return;
  }

  const dataTable = new DataTable.Api(table);

  table.querySelectorAll(TOGGLE_SELECTOR).forEach((viewBtn) => {
    if (viewBtn.closest("tr.tc-versions-control")) return;

    const parentTableRow = viewBtn.closest("tr");
    if (!parentTableRow) return;

    const versionToggleTableRow = createVersionToggleTableRow(viewBtn);
    parentTableRowByToggle.set(viewBtn, parentTableRow);
    versionToggleTableRowByToggle.set(viewBtn, versionToggleTableRow);
    dataTable.row(parentTableRow).child(versionToggleTableRow).show();
  });
}

function showToggleAndVersionRows(viewBtn, versionTableRows = []) {
  const dataTable = testCasesDataTable();
  const parentTableRow = parentTableRowByToggle.get(viewBtn);
  const versionToggleTableRow = versionToggleTableRowByToggle.get(viewBtn);
  if (!dataTable || !parentTableRow || !versionToggleTableRow) return false;

  const childRows = versionTableRows.length
    ? [versionToggleTableRow, ...versionTableRows]
    : [versionToggleTableRow];
  dataTable.row(parentTableRow).child(childRows).show();
  return true;
}

function attachVersionRows(viewBtn, mount) {
  const versionTableRows = [...mount.querySelectorAll("tr.tc-versions-row")];
  if (!versionTableRows.length) return false;

  // Keep references to the version rows so Hide can remove them from the table while
  // View can put the same rows back without requesting the server again.
  versionTableRowsByToggle.set(viewBtn, versionTableRows);
  if (!showToggleAndVersionRows(viewBtn, versionTableRows)) return false;

  // Version rows can include "Show more" text. Add the toggle functionality
  // since they were not in the table when the page initially settled.
  bindTruncateToggles(document.querySelector(TABLE_SELECTOR));
  return true;
}

function toggleVersions(viewBtn) {
  const versionTableRows = versionTableRowsByToggle.get(viewBtn) || [];
  const expanded = viewBtn.getAttribute("aria-expanded") === "true";

  if (expanded) {
    showToggleAndVersionRows(viewBtn);
    setToggleExpanded(viewBtn, false);
    return;
  }

  showToggleAndVersionRows(viewBtn, versionTableRows);
  setToggleExpanded(viewBtn, true);
}

// The HTMX trigger is set to click once. This handler shows or hides version rows
// without making additional fetch requests.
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

// If the versions request fails after we disable the button, re-enable it so that
// the user may try again.
document.body.addEventListener("htmx:responseError", (event) => {
  const elt = event.detail?.elt;
  if (!elt?.matches?.(TOGGLE_SELECTOR)) return;
  setToggleLoading(elt, false);
});

// sendError handles network failures where the request never received a response.
document.body.addEventListener("htmx:sendError", (event) => {
  const elt = event.detail?.elt;
  if (!elt?.matches?.(TOGGLE_SELECTOR)) return;
  setToggleLoading(elt, false);
});

// The latest version arrives after the table and may be detached during paging.
document.addEventListener("click", (event) => {
  const button = event.target.closest("[data-media-more]");
  if (!button) return;
  const popover = bootstrap.Popover.getOrCreateInstance(button, {
    trigger: "manual",
    customClass: "media-popover",
    animation: false,
  });
  if (button.getAttribute("aria-expanded") === "true") {
    popover.hide();
    return;
  }

  button.focus();
  button.setAttribute("aria-expanded", "true");
  const dismiss = () => popover.hide();
  button.addEventListener("blur", dismiss);
  button.addEventListener("hidden.bs.popover", () => {
    button.setAttribute("aria-expanded", "false");
    button.removeEventListener("blur", dismiss);
    popover.dispose();
  }, { once: true });
  popover.show();
});

document.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && event.target.matches("[data-media-more]")) {
    bootstrap.Popover.getInstance(event.target)?.hide();
  }
});
