import { enableSelect2Validation, formValidation } from "../../../main.js";

const addProviderForm = "#addProviderForm"; 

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
  if (!event.target.closest(addProviderForm)) return;

  const testConnectionResult = document.getElementById("testConnectionResult");
  if (testConnectionResult) {
    testConnectionResult.replaceChildren();
  }

  const providerFormError = document.getElementById("addProviderFormError");
  if (providerFormError) {
    providerFormError.classList.add("d-none");
    providerFormError.querySelector("[data-error]")?.replaceChildren();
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

// Set up event delegation for credential and provider type changes.
document.body.addEventListener("change", (event) => {
  if (event.target.id === "providerCredentialType") {
    updateAuthFields(event.target);
  }
  if (event.target.id !== "providerName") return;
  if (!event.target.closest(addProviderForm)) return;

  const providerSelect = event.target;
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


document.body.addEventListener("htmx:afterSettle", () => {
  // Validate add provider form.
  if (document.querySelector(addProviderForm)) {
    formValidation(addProviderForm);
  }
});

// Toggle a password field between masked and visible text.
document.body.addEventListener("click", (event) => {
  const button = event.target.closest(".toggleProviderPasswordButton");
  if (!button) return;

  const input = document.getElementById(button.dataset.passwordTarget);
  const icon = button.querySelector("i");
  if (!input || !icon) return;

  const isPasswordType = input.type === "password";
  input.type = isPasswordType ? "text" : "password";
  icon.classList.toggle("fa-eye", isPasswordType);
  icon.classList.toggle("fa-eye-slash", !isPasswordType);
});

// Enable select2 validation recheck for add provider form.
enableSelect2Validation("#addProviderForm");