import { initializeGlobalCatalogRulesToggles } from "./globalCatalogRules.js";
import "./modal_logic/add_catalog_rule.js";
import "./modal_logic/add_provider.js";
import { initializeSelect2 } from "../../ui/select2.js";

htmx.onLoad((content) => {
  initializeSelect2(content);
});

initializeGlobalCatalogRulesToggles();