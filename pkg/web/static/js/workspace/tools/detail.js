import { formValidation } from "../../main.js";

const integrationFormSelectors = [
  "#editIntegrationForm",
  "#integrationOAuthForm",
];

// Integration forms are loaded into modal containers by HTMX, so initialize
// validation when each form enters the document.
htmx.onLoad((content) => {
  integrationFormSelectors.forEach((selector) => {
    const form = content.matches?.(selector)
      ? content
      : content.querySelector?.(selector);

    if (form && !$(form).data("validator")) {
      formValidation(selector);
    }
  });
});
