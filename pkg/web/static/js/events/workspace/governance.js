export function initializeGlobalCatalogRuleEvents() {
  document.body.addEventListener("global-catalog-rule-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "addGlobalCatalogRuleForm") return;

    const modal = bootstrap.Modal.getInstance(
      document.getElementById("addGlobalCatalogRuleModal"),
    );
    modal?.hide();
    elt.reset();
  });
}
