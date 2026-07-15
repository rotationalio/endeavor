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