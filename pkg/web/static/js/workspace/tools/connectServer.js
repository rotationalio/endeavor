import { formValidation } from "../../main.js";

document.addEventListener("DOMContentLoaded", () => {
  const connectServerForm = "#connectServerForm";
  // Turn on the shared form validation when this form is present.
  if (document.querySelector(connectServerForm)) {
    formValidation(connectServerForm);
  }

  // Find the controls used to configure an OAuth client.
  const clientType = document.getElementById("oauth-client-type");
  const clientFields = document.querySelector("[data-oauth-client-fields]");
  const clientId = document.getElementById("oauth-client-id");
  const clientSecretGroup = document.querySelector("[data-oauth-client-secret]");
  const clientSecret = document.getElementById("oauth-client-secret");
  // The OAuth controls are optional, so stop if this page does not have them.
  if (!clientType || !clientFields || !clientId || !clientSecretGroup || !clientSecret) {
    return;
  }

  // Show, hide, and require only the fields needed for the selected client type.
  const updateOAuthFields = () => {
    const hasClient = clientType.value !== "none";
    const confidential = clientType.value === "confidential";
    clientFields.classList.toggle("d-none", !hasClient);
    clientId.disabled = !hasClient;
    clientId.required = hasClient;
    clientSecretGroup.classList.toggle("d-none", !confidential);
    clientSecret.disabled = !confidential;
    clientSecret.required = confidential;
  };

  // Keep the fields in sync when the user changes the client type.
  clientType.addEventListener("change", updateOAuthFields);
  // Apply the correct state to the fields on the initial page load.
  updateOAuthFields();
});