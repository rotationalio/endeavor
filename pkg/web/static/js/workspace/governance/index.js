import { initializeModelProvidersTable, initializeGlobalCatalogRulesTable } from "./datatables.js";
import { initializeGlobalCatalogRulesToggles } from "./globalCatalogRules.js";

htmx.onLoad((content) => {
  initializeModelProvidersTable(content);
  initializeGlobalCatalogRulesTable(content);
  initializeGlobalCatalogRulesToggles(content);
});
