export function initializeGlobalCatalogRuleEvents() {
  document.body.addEventListener("mgp-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "addGovernancePolicyForm") return;

    const modal = bootstrap.Modal.getInstance(
      document.getElementById("addGlobalCatalogRuleModal"),
    );
    modal?.hide();
    elt.reset();
  });
}
