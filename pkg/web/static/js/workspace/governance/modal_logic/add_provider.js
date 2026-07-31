// Show only the selected authentication fields and validate active inputs.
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

// Clear the last connectivity result whenever provider configuration changes.
document.body.addEventListener("change", (event) => {
  if (!event.target.closest("#addProviderForm")) return;

  const testConnectionResult = document.getElementById("testConnectionResult");
  if (testConnectionResult) {
    testConnectionResult.replaceChildren();
  }
});

// Clear the connectivity result after the modal closes.
document.body.addEventListener("hidden.bs.modal", (event) => {
  if (event.target.id !== "addProviderModal") return;

  const testConnectionResult = document.getElementById("testConnectionResult");
  if (testConnectionResult) {
    testConnectionResult.replaceChildren();
  }
});

// Set up event delegation for credential type changes.
document.body.addEventListener("change", (event) => {
  if (event.target.id === "providerCredentialType") {
    updateAuthFields(event.target);
  }
});

export function initializeAddProviderModal() {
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

  const authTypeSelect = document.getElementById("providerCredentialType");
  if (authTypeSelect) {
    updateAuthFields(authTypeSelect);
  }

  // Handle provider changes, including selects inserted by HTMX.
  const providerSelect = document.getElementById("providerName");
  if (providerSelect) {
    if (providerSelect.dataset.providerLogicBound === "true") return;
    providerSelect.dataset.providerLogicBound = "true";

    providerSelect.addEventListener("change", () => {
      const inputContainer = document.getElementById("providerInputContainer");
      if (!inputContainer) return;

      if (!providerSelect.value) {
        inputContainer.replaceChildren();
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
}

// Bind password visibility controls after HTMX inserts the provider form.
document.body.addEventListener("htmx:afterSettle", (event) => {
   // Initialize the add provider modal after HTMX settles.
   initializeAddProviderModal();

  event.target.querySelectorAll(".toggleProviderPasswordButton").forEach((button) => {
    button.addEventListener("click", toggleProviderPassword);
  });
});

// Toggle a password field between masked and visible text.
function toggleProviderPassword(event) {
  const button = event.currentTarget;
  const input = document.getElementById(button.dataset.passwordTarget);
  const icon = button.querySelector("i");
  if (!input || !icon) return;

  const isPasswordType = input.type === "password";
  input.type = isPasswordType ? "text" : "password";
  icon.classList.toggle("fa-eye", isPasswordType);
  icon.classList.toggle("fa-eye-slash", !isPasswordType);
}
