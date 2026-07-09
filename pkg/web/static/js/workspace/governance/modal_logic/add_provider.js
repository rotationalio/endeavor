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

  // Toggle visibility for the masked API key field.
  const button = root.querySelector("#toggleProviderAPIKeyButton")
    || document.getElementById("toggleProviderAPIKeyButton");
  if (!button || button.dataset.toggleBound === "true") return;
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
