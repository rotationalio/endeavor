export function initializeCatalogRuleEvents() {
  document.body.addEventListener("mgp-created", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "addGovernancePolicyForm") return;

    const modal = bootstrap.Modal.getInstance(
      document.getElementById("addCatalogRuleModal"),
    );
    modal?.hide();
    elt.reset();
  });

  document.body.addEventListener("mgp-deleted", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "deleteButton") return;

    const modal = bootstrap.Modal.getInstance(
      document.getElementById("deleteModal"),
    );
    modal?.hide();
  });

  document.body.addEventListener("mgp-updated", (e) => {
    const elt = e.detail?.elt;
    if (elt?.id !== "editGovernancePolicyForm") return;

    const modal = bootstrap.Modal.getInstance(
      document.getElementById("editModal"),
    );
    modal?.hide();
    elt.reset();
  });
}
