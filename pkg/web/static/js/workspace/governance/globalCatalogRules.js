export function initializeGlobalCatalogRulesToggles() {
  const rows = document.querySelectorAll(".global-catalog-rule-row");
  if (!rows.length) return;

  const activeCountEl = document.querySelector("#globalCatalogRulesActiveCount");

  const updateActiveCount = () => {
    if (!activeCountEl) return;
    const activeCount = document.querySelectorAll(".global-catalog-rule-toggle:checked").length;
    activeCountEl.textContent = activeCount;
  };

  rows.forEach((row) => {
    const toggle = row.querySelector(".global-catalog-rule-toggle");
    const statusLabel = row.querySelector(".global-catalog-rule-status");
    if (!toggle) return;

    toggle.addEventListener("change", () => {
      row.classList.toggle("opacity-50", !toggle.checked);
      if (statusLabel) {
        statusLabel.textContent = toggle.checked ? "Active" : "Inactive";
      }
      updateActiveCount();
    });
  });
}
