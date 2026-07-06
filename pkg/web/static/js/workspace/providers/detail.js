import { initializeModelCatalogTable } from "./datatables.js";
import { initializeProviderGovernanceRulesToggles } from "./providerGovernanceRules.js";

// Initialize the model catalog DataTable whenever htmx loads content — both the
// initial page load and any subsequent HTMX refreshes of the catalog partial.
htmx.onLoad((content) => {
  initializeModelCatalogTable(content);
});

// Toggle API Key visibility.
// TODO: Move into an afterSettle event if the API keys table is rendered separately
// from the providers/single.html partial.
document.getElementById('toggleKeyButton').addEventListener('click', () => {
  const toggleKey = document.getElementById('toggleKey');
  const toggleKeyIcon = document.getElementById('toggleKeyIcon');

  if (!toggleKey || !toggleKeyIcon) return;

  toggleKey.type = toggleKey.type === 'password' ? 'text' : 'password';
  toggleKeyIcon.classList.toggle('fa-eye');
  toggleKeyIcon.classList.toggle('fa-eye-slash');
});

initializeProviderGovernanceRulesToggles();