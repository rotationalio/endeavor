import { formValidation } from "../../main.js";
import { initializeModelCatalogTable, initializeProviderCredentialListTable } from "./datatables.js";
import { initializeProviderGovernanceRulesToggles } from "./providerGovernanceRules.js";
import "../governance/modal_logic/add_global_catalog_rule.js";

// Initialize the model catalog DataTable whenever htmx loads content — both the
// initial page load and any subsequent HTMX refreshes of the catalog partial.
htmx.onLoad((content) => {
  initializeProviderCredentialListTable(content);
  initializeModelCatalogTable(content);
});

initializeProviderGovernanceRulesToggles();

document.body.addEventListener('htmx:afterSettle', (event) => {
  // Initialize form validation for the add API key form.
  formValidation("#addAPIKeyForm");

  // Ensure the toggle key button has been swapped into the DOM and toggle
  // the API key's visibility.
  const toggleKeyButton = event.target.querySelector("#toggleKeyButton");
  if (!toggleKeyButton) return;
  toggleKeyButton.addEventListener('click', toggleKeyVisibility);
});

  // Show/hide the API key in the Add API Key form.
function toggleKeyVisibility() {
  const toggleKeyInput = document.getElementById('toggleKey');
  const toggleKeyIcon = document.getElementById('toggleKeyIcon');
  if (!toggleKeyInput || !toggleKeyIcon) return;

  const isPasswordType = toggleKeyInput.type === 'password';
  toggleKeyInput.type = isPasswordType ? 'text' : 'password';
  toggleKeyIcon.classList.toggle('fa-eye', isPasswordType);
  toggleKeyIcon.classList.toggle('fa-eye-slash', !isPasswordType);
}