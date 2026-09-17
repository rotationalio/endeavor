const CHECKBOX_SELECTOR = "input[name='test_case_version_ids[]']";

// Stable snapshot of checked version IDs for dirty-checking the save button.
function checkedVersionValues(testCasesSelect) {
  return [...testCasesSelect.querySelectorAll(`${CHECKBOX_SELECTOR}:checked`)]
    .map((el) => el.value)
    .sort()
    .join(",");
}

// Update each test case's "N selected" badge from its version checkboxes.
function syncVersionSelectionBadges(container = document) {
  container.querySelectorAll("[data-testcase-collapse]").forEach((group) => {
    const id = group.dataset.testcaseId;
    const badge = document.getElementById("tc-selected-badge-" + id);
    if (!badge) return;

    const count = group.querySelectorAll(`${CHECKBOX_SELECTOR}:checked`).length;
    badge.textContent = `${count} selected`;
    badge.classList.toggle("d-none", count === 0);
  });
}

// Enable Save only when the selection differs from the last saved baseline,
// unless data-pending-save (DefaultSelectAll) forces it enabled until first save.
function syncSaveTestCasesButton(fromChange = false) {
  const testCasesSelect = document.getElementById("testCasesSelect");
  const btn = document.getElementById("saveTestCasesButton");
  if (!testCasesSelect || !btn) return;

  const current = checkedVersionValues(testCasesSelect);
  if (!current) {
    btn.disabled = true;
    return;
  }

  if (testCasesSelect.dataset.pendingSave === "true") {
    btn.disabled = false;
    return;
  }

  if (fromChange) {
    btn.disabled = current === testCasesSelect.dataset.initial;
  }
}

// Capture the baseline selection and refresh badges/button after HTMX swaps.
function initTestCaseSelect() {
  const testCasesSelect = document.getElementById("testCasesSelect");
  if (!testCasesSelect) return;

  // Keep pending-save until a successful POST; don't overwrite that baseline yet.
  if (testCasesSelect.dataset.pendingSave !== "true") {
    testCasesSelect.dataset.initial = checkedVersionValues(testCasesSelect);
  }

  syncVersionSelectionBadges(testCasesSelect);
  syncSaveTestCasesButton(false);
}

function isTestCaseSelectSettleTarget(target) {
  if (!target) return false;
  if (target.id === "testCasesSelect" || target.id === "testCasesSelectMount") return true;
  return Boolean(target.querySelector?.("#testCasesSelect"));
}

document.body.addEventListener("change", (event) => {
  if (!event.target.matches?.(CHECKBOX_SELECTOR)) return;
  if (!event.target.closest("#testCasesSelect")) return;

  syncSaveTestCasesButton(true);
  syncVersionSelectionBadges();
});

document.body.addEventListener("htmx:afterSettle", (event) => {
  if (!isTestCaseSelectSettleTarget(event.detail?.target)) return;
  initTestCaseSelect();
});

// After a successful save, treat the current checkboxes as the new baseline.
document.body.addEventListener("htmx:afterRequest", (event) => {
  const elt = event.detail?.elt;
  const form = elt?.id === "testCasesForm" ? elt : elt?.closest?.("#testCasesForm");
  if (!form || !event.detail?.successful) return;

  const testCasesSelect = document.getElementById("testCasesSelect");
  if (!testCasesSelect) return;

  delete testCasesSelect.dataset.pendingSave;
  testCasesSelect.dataset.initial = checkedVersionValues(testCasesSelect);

  const btn = document.getElementById("saveTestCasesButton");
  if (btn) btn.disabled = true;
});
