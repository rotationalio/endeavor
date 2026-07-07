export function initializeProviderGovernanceRulesToggles() {
    const rows = document.querySelectorAll(".provider-governance-rule-row");
    if (!rows.length) return;
  
    const activeCountEl = document.querySelector("#providerGovernanceRulesActiveCount");
  
    const updateActiveCount = () => {
      if (!activeCountEl) return;
      const activeCount = document.querySelectorAll(".provider-governance-rule-toggle:checked").length;
      activeCountEl.textContent = activeCount;
    };
  
    rows.forEach((row) => {
      const toggle = row.querySelector(".provider-governance-rule-toggle");
      const statusLabel = row.querySelector(".provider-governance-rule-status");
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
  