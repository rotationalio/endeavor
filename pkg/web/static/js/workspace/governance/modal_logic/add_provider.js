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

function setDefaultContainersVisibility() {
    // Hide all provider-specific containers by default.
    setContainerVisible(document.getElementById("providerAzureEndpointContainer"), false);
    setContainerVisible(document.getElementById("providerAccessKeyIdContainer"), false);
    setContainerVisible(document.getElementById("providerSecretAccessKeyContainer"), false);
    setContainerVisible(document.getElementById("providerRegionContainer"), false);
    setContainerVisible(document.getElementById("providerAccessTokenContainer"), false);
    setContainerVisible(document.getElementById("providerBaseURLContainer"), false);

    // Show the API key container for all providers by default; hide it independently.
    setContainerVisible(document.getElementById("providerAPIKeyContainer"), true);
    // Default API key placeholder for all providers.
    const apiKeyInput = document.getElementById("providerAPIKey");
    if (!apiKeyInput) return;
    apiKeyInput.placeholder = "API key";
}

const providerHandlers = {
    // OpenAI-specific logic.
    // Custom API key placeholder for OpenAI.
    openai: ({ form, modal, select }) => {
        // Custom API key placeholder for OpenAI.
        const apiKeyInput = document.getElementById("providerAPIKey");
        if (!apiKeyInput) return;
        apiKeyInput.placeholder = "sk-...";
    },

    // Anthropic-specific logic.
    // Custom API key placeholder for Anthropic.
    anthropic: ({ form, modal, select }) => {
        // Custom API key placeholder for Anthropic.
        const apiKeyInput = document.getElementById("providerAPIKey");
        if (!apiKeyInput) return;
        apiKeyInput.placeholder = "sk-ant-...";
    },

    // Azure OpenAI-specific logic.
    // Show the Azure endpoint container for Azure OpenAI.
    azure: ({ form, modal, select }) => {
        // Show the Azure endpoint container for Azure OpenAI.
        setContainerVisible(document.getElementById("providerAzureEndpointContainer"), true);

        // Custom API key placeholder for Azure OpenAI.
        const apiKeyInput = document.getElementById("providerAPIKey");
        if (!apiKeyInput) return;
        apiKeyInput.placeholder = "Azure API key";
    },

    // OpenRouter-specific logic.
    // Custom API key placeholder for OpenRouter.
    openrouter: ({ form, modal, select }) => {
        const apiKeyInput = document.getElementById("providerAPIKey");
        if (!apiKeyInput) return;
        apiKeyInput.placeholder = "sk-or-...";
    },

    // AWS Bedrock-specific logic.
    // Show the AWS credentials containers for AWS Bedrock and hide the API key container.
    awsbedrock: ({ form, modal, select }) => {
        // Show the AWS credentials containers for AWS Bedrock.
        setContainerVisible(document.getElementById("providerAccessKeyIdContainer"), true);
        // Show the secret access key container for AWS Bedrock.
        setContainerVisible(document.getElementById("providerSecretAccessKeyContainer"), true);
        // Show the region container for AWS Bedrock.
        setContainerVisible(document.getElementById("providerRegionContainer"), true);
        // Hide the API key container for AWS Bedrock.
        setContainerVisible(document.getElementById("providerAPIKeyContainer"), false);
    },

    // Hugging Face-specific logic.
    // Show the access token container for Hugging Face and hide the API key container.
    huggingface: ({ form, modal, select }) => {
        // Show the access token container for Hugging Face.
        setContainerVisible(document.getElementById("providerAccessTokenContainer"), true);
        // Hide the API key container for Hugging Face.
        setContainerVisible(document.getElementById("providerAPIKeyContainer"), false);
    },

    // LiteLLM-specific logic.
    // Show the base URL container for LiteLLM.
    litellm: ({ form, modal, select }) => {
        // Show the base URL container for LiteLLM.
        setContainerVisible(document.getElementById("providerBaseURLContainer"), true);

        // Custom API key placeholder for LiteLLM; API key is optional.
        const apiKeyInput = document.getElementById("providerAPIKey");
        if (!apiKeyInput) return;
        apiKeyInput.placeholder = "sk-... (optional if no auth)";
        apiKeyInput.removeAttribute("required");
    },
};

// Default handler for the provider credential name input.
function defaultHandler({ select }) {
    const input = document.getElementById("providerCredentialName");
    if (!input) return;
    const selected = select.options[select.selectedIndex];
    if (!selected || !select.value || selected.value === "default") {
        input.placeholder = "e.g. My provider key";
        return;
    }
    input.placeholder = `e.g. ${selected.text.trim()} production`;
}

export function initializeAddProviderModal(root = document) {
  const select = root.querySelector("#providerName");
  if (!select) return;
  if (select.dataset.providerLogicBound === "true") return;
  select.dataset.providerLogicBound = "true";

  const form = document.getElementById("addProviderForm");
  const modal = document.getElementById("addProviderModal");
  const addProviderButton = document.getElementById("addProviderButton");
  const testConnectionButton = document.getElementById("testConnectionButton");

  // The Add Provider button is gated on a successful Test Connection. Any
  // change to the form inputs invalidates the last test result and re-disables
  // submission until the connection is re-tested.
  const resetTestConnectionGate = () => {
    if (addProviderButton) addProviderButton.disabled = true;
  };

  if (testConnectionButton) {
    testConnectionButton.addEventListener("htmx:afterRequest", (e) => {
      if (!e.detail.successful) return;
      if (addProviderButton) addProviderButton.disabled = false;
    });
  }

  if (form) {
    form.addEventListener("input", resetTestConnectionGate);
    form.addEventListener("change", resetTestConnectionGate);
  }

  // Sync placeholder + conditional fields to the select's current value.
  const dispatch = () => {
    const ctx = { form, modal, select, value: select.value };
    defaultHandler(ctx);
    // Hide all conditional fields first; each provider handler unhides its own.
    setDefaultContainersVisibility();
    const handler = providerHandlers[select.value];
    if (handler) handler(ctx);
    // Switching providers invalidates any prior test result.
    resetTestConnectionGate();
  };

  // Trigger the handler for the provider name select change upon provider name select change.
  select.addEventListener("change", dispatch);

  // Form reset on close doesn't fire change, so re-sync on open.
  if (modal) {
    modal.addEventListener("shown.bs.modal", dispatch);
  }

  // Cover server-side preselection; HTML defaults handle the empty state.
  dispatch();

  // Toggle visibility for each masked credential field.
  const togglePairs = [
    ["toggleAccessKeyIDButton", "providerAccessKeyID", "toggleAccessKeyIDIcon"],
    ["toggleSecretAccessKeyButton", "providerSecretAccessKey", "toggleSecretAccessKeyIcon"],
    ["toggleAccessTokenButton", "providerAccessToken", "toggleAccessTokenIcon"],
    ["toggleProviderAPIKeyButton", "providerAPIKey", "toggleProviderAPIKeyIcon"],
  ];
  for (const [buttonId, inputId, iconId] of togglePairs) {
    const button = document.getElementById(buttonId);
    if (!button || button.dataset.toggleBound === "true") continue;
    button.dataset.toggleBound = "true";
    button.addEventListener("click", () => {
      const input = document.getElementById(inputId);
      const icon = document.getElementById(iconId);
      if (!input || !icon) return;
      input.type = input.type === "password" ? "text" : "password";
      icon.classList.toggle("fa-eye");
      icon.classList.toggle("fa-eye-slash");
    });
  }
}
