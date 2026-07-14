import { initializeModelProvidersTable, initializeGlobalCatalogRulesTable } from "./datatables.js";
import { initializeGlobalCatalogRulesToggles } from "./globalCatalogRules.js";
import { initializeAddProviderModal } from "./modal_logic/add_provider.js";
import { initializeAddGlobalCatalogRuleModal } from "./modal_logic/add_global_catalog_rule.js";
import { initializeSelect2 } from "../../ui/select2.js";

htmx.onLoad((content) => {
  initializeModelProvidersTable(content);
  initializeGlobalCatalogRulesTable(content);
  initializeAddProviderModal(content);
  initializeAddGlobalCatalogRuleModal(content);
  initializeSelect2(content);
});

initializeGlobalCatalogRulesToggles();

// Use htmx:configRequest to modify form parameters.
document.body.addEventListener("htmx:configRequest", (event) => {
  // Add the endpoint and catalog URL for the selected provider 
  // to the request payload.
  if (event.detail.target.id === "addProviderForm") {
    const form = event.detail.parameters;
    const providerSelect = event.detail.target.querySelector("#providerName");
    const selectedProvider = providerSelect?.options[providerSelect.selectedIndex];
    form.endpoint = selectedProvider?.dataset.endpoint ?? '';
    form.catalog_url = selectedProvider?.dataset.catalogUrl ?? '';
  }
});