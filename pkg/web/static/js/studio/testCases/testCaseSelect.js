const CHECKBOX_SELECTOR = "input[name='test_case_version_ids[]']";

function checkedVersionValues(root) {
  return [...root.querySelectorAll(`${CHECKBOX_SELECTOR}:checked`)]
    .map((el) => el.value)
    .sort()
    .join(",");
}

function syncVersionSelectionBadges(scope = document) {
  scope.querySelectorAll("[data-testcase-collapse]").forEach((group) => {
    const id = group.dataset.testcaseId;
    const badge = document.getElementById("tc-selected-badge-" + id);
    if (!badge) return;

    const count = group.querySelectorAll(`${CHECKBOX_SELECTOR}:checked`).length;
    badge.textContent = `${count} selected`;
    badge.classList.toggle("d-none", count === 0);
  });
}

function syncSaveTestCasesButton(fromChange = false) {
  const root = document.getElementById("testCasesSelect");
  const btn = document.getElementById("saveTestCasesButton");
  if (!root || !btn) return;

  const current = checkedVersionValues(root);
  if (!current) {
    btn.disabled = true;
    return;
  }

  if (root.dataset.pendingSave === "true") {
    btn.disabled = false;
    return;
  }

  if (fromChange) {
    btn.disabled = current === root.dataset.initial;
  }
}

function initTestCaseSelect() {
  const root = document.getElementById("testCasesSelect");
  if (!root) return;

  if (root.dataset.pendingSave !== "true") {
    root.dataset.initial = checkedVersionValues(root);
  }

  syncVersionSelectionBadges(root);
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

document.body.addEventListener("htmx:afterRequest", (event) => {
  const elt = event.detail?.elt;
  const form = elt?.id === "testCasesForm" ? elt : elt?.closest?.("#testCasesForm");
  if (!form || !event.detail?.successful) return;

  const root = document.getElementById("testCasesSelect");
  if (!root) return;

  delete root.dataset.pendingSave;
  root.dataset.initial = checkedVersionValues(root);

  const btn = document.getElementById("saveTestCasesButton");
  if (btn) btn.disabled = true;
});
