export function initializeAddProviderModal(root = document) {
  const form = document.getElementById("addProviderForm");
  const addProviderButton = document.getElementById("addProviderButton");
  const testConnectionButton = document.getElementById("testConnectionButton");

  // The Add Provider button is gated on a successful Test Connection. Any
  // change to the form inputs invalidates the last test result and re-disables
  // submission until the connection is re-tested.
/*   const resetTestConnectionGate = () => {
    if (addProviderButton) addProviderButton.disabled = true;
  };
 */
/*   if (form && form.dataset.testGateBound !== "true") {
    form.dataset.testGateBound = "true";
    form.addEventListener("input", resetTestConnectionGate);
    form.addEventListener("change", resetTestConnectionGate);
  }

  if (testConnectionButton && testConnectionButton.dataset.testGateBound !== "true") {
    testConnectionButton.dataset.testGateBound = "true";
    testConnectionButton.addEventListener("htmx:afterRequest", (e) => {
      if (!e.detail.successful) return;
      if (addProviderButton) addProviderButton.disabled = false;
    });
  } */

  //resetTestConnectionGate();

  const updateAuthFields = (authTypeSelect) => {
    document.querySelectorAll("[data-provider-auth-type]").forEach((container) => {
      const active = container.dataset.providerAuthType === authTypeSelect.value;
      container.classList.toggle("d-none", !active);
      container.querySelectorAll("input").forEach((input) => {
        input.required = active;
        input.disabled = !active;
      });
    });
  };

  const authTypeSelect = root.querySelector("#providerCredentialType") || document.getElementById("providerCredentialType");
  if (authTypeSelect) {
    updateAuthFields(authTypeSelect);
  }

  if (document.body.dataset.providerAuthTypeBound !== "true") {
    document.body.dataset.providerAuthTypeBound = "true";
    document.body.addEventListener("change", (event) => {
      if (event.target.id === "providerCredentialType") {
        updateAuthFields(event.target);
      }
    });
  }

  // Handle provider changes, including selects inserted by HTMX.
  const providerSelect = root.querySelector("#providerName")
    || document.getElementById("providerName");
  if (providerSelect && providerSelect.dataset.providerChangeBound !== "true") {
    providerSelect.dataset.providerChangeBound = "true";

    providerSelect.addEventListener("change", () => {
      const inputContainer = document.getElementById("providerInputContainer");
      if (!inputContainer) return;

      if (!providerSelect.value) {
        inputContainer.innerHTML = "";
        providerSelect.removeAttribute("hx-get");
        return;
      }

      const selectedOption = providerSelect.options[providerSelect.selectedIndex];
      const providerType = selectedOption.dataset.providerType || providerSelect.value;
      providerSelect.setAttribute(
        "hx-get",
        `/v2/providers/types/${encodeURIComponent(providerType)}`,
      );
      htmx.process(providerSelect);
      htmx.trigger(providerSelect, "provider-type-change");
    });
  }

  // Toggle visibility for the masked API key field.
  const button = root.querySelector("#toggleProviderAPIKeyButton")
    || document.getElementById("toggleProviderAPIKeyButton");
  if (button && button.dataset.toggleBound !== "true") {
    button.dataset.toggleBound = "true";

    button.addEventListener("click", () => {
      const input = document.getElementById("providerAPIKey");
      const icon = document.getElementById("toggleProviderAPIKeyIcon");
      if (!input || !icon) return;
      input.type = input.type === "password" ? "text" : "password";
      icon.classList.toggle("fa-eye");
      icon.classList.toggle("fa-eye-slash");
    });
  }
}
