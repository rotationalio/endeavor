import { initializeModelProvidersTable, initializeGlobalCatalogRulesTable } from "./datatables.js";
import { initializeGlobalCatalogRulesToggles } from "./globalCatalogRules.js";
import { initializeAddProviderModal } from "./modal_logic/add_provider.js";
import { initializeAddGlobalCatalogRuleModal } from "./modal_logic/add_global_catelog_rule.js";

htmx.onLoad((content) => {
  initializeModelProvidersTable(content);
  initializeGlobalCatalogRulesTable(content);
  initializeAddProviderModal(content);
  initializeAddGlobalCatalogRuleModal(content);
});

initializeGlobalCatalogRulesToggles();
