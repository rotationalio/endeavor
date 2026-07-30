// Toggle visibility and keep `required` in sync; `d-none` alone won't
// stop the browser from validating empty hidden fields.
function setContainerVisible(container, visible) {
    if (!container) return;
    container.classList.toggle("d-none", !visible);
    container.querySelectorAll("input, select, textarea").forEach(el => {
        if (visible) el.setAttribute("required", "");
        else el.removeAttribute("required");
    });
}

function setRuleTypeDescription(description) {
    if (!description) return;
    const ruleTypeDescriptionContainer = document.getElementById("ruleTypeDescriptionContainer");
    if (!ruleTypeDescriptionContainer) return;
    ruleTypeDescriptionContainer.textContent = description;
}

function setDefaultContainersVisibility() {
    // Hide all provider-specific containers by default.
    setContainerVisible(document.getElementById("permittedLicensesContainer"), false);
    setContainerVisible(document.getElementById("actionContainer"), false);
    setContainerVisible(document.getElementById("licensorsContainer"), false);
    setContainerVisible(document.getElementById("modelSizeContainer"), false);
    setContainerVisible(document.getElementById("inputCostCeilingContainer"), false);
    setContainerVisible(document.getElementById("outputCostCeilingContainer"), false);
    setContainerVisible(document.getElementById("energyLevelContainer"), false);
}

const providerHandlers = {
    // Auto latest version-specific logic.
    // Show the rule type description container for auto latest version.
    auto_latest_version: ({ form, modal, select }) => {
      setRuleTypeDescription("Always resolve to the latest available version of a model");
    },

    // License type-specific logic.
    // Show the permitted licenses container for license type.
    license_type: ({ form, modal, select }) => {
        // Show the permitted licenses container for license type.
        setContainerVisible(document.getElementById("permittedLicensesContainer"), true);
        setRuleTypeDescription("Restrict which license types are permitted");
    },

    // Licensor-specific logic.
    // Show the action container for licensor.
    licensor: ({ form, modal, select }) => {
        // Show the action container for licensor.
        setContainerVisible(document.getElementById("actionContainer"), true);
        // Show the licensors container for licensor.
        setContainerVisible(document.getElementById("licensorsContainer"), true);
        setRuleTypeDescription("Block or allow models from specific licensors");
    },

    // Model size-specific logic.
    // Show the model size container for model size.
    model_size: ({ form, modal, select }) => {
        // Show the model size container for model size.
        setContainerVisible(document.getElementById("modelSizeContainer"), true);
        setRuleTypeDescription("Set a maximum parameter count (in billions)");
    },

    // AWS Bedrock-specific logic.
    // Show the cost ceiling container for cost ceiling.
    cost_ceiling: ({ form, modal, select }) => {
        // Show the cost ceiling container for cost ceiling.
        setContainerVisible(document.getElementById("inputCostCeilingContainer"), true);
        setContainerVisible(document.getElementById("outputCostCeilingContainer"), true);
        setRuleTypeDescription("Cap input and/or output pricing per 1M tokens");
    },

    // Hugging Face-specific logic.
    // Show the energy usage container for energy usage.
    energy_usage: ({ form, modal, select }) => {
        // Show the energy usage container for energy usage.
        setContainerVisible(document.getElementById("energyLevelContainer"), true);
        setRuleTypeDescription("Set a maximum energy consumption level");
    },
};

export function initializeAddGlobalCatalogRuleModal(root = document) {
  const policySelect = root.querySelector("#governancePolicyType");
  if (policySelect) {
    if (policySelect.dataset.policyTypeLogicBound === "true") return;
    policySelect.dataset.policyTypeLogicBound = "true";

    policySelect.addEventListener("change", () => {
      const inputContainer = document.getElementById("ruleInputContainer");
      if (!inputContainer) return;

      if (!policySelect.value) {
        inputContainer.replaceChildren();
        policySelect.removeAttribute("hx-get");
        return;
      }

      policySelect.setAttribute(
        "hx-get",
        `/v2/models/governance/types/${encodeURIComponent(policySelect.value)}`,
      );
      htmx.process(policySelect);
      htmx.trigger(policySelect, "policy-type-change");
    });
    return;
  }

  const select = root.querySelector("#ruleTypeName");
  if (!select) return;
  if (select.dataset.ruleTypeLogicBound === "true") return;
  select.dataset.ruleTypeLogicBound = "true";

  const form = document.getElementById("addGlobalCatalogRuleForm");
  const modal = document.getElementById("addGlobalCatalogRuleModal");

  // Sync placeholder + conditional fields to the select's current value.
  const dispatch = () => {
    const ctx = { form, modal, select, value: select.value };
    // Hide all conditional fields first; each provider handler unhides its own.
    setDefaultContainersVisibility();
    const handler = providerHandlers[select.value];
    if (handler) handler(ctx);
  };

  // Trigger the handler for the rule type select change upon rule type select change.
  select.addEventListener("change", dispatch);

  // Form reset on close doesn't fire change, so re-sync on open.
  if (modal) {
    modal.addEventListener("shown.bs.modal", dispatch);
  }

  // Cover server-side preselection; HTML defaults handle the empty state.
  dispatch();
}
