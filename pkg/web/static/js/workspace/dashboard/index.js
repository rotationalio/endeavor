import { formValidation } from "../../main.js";

// Validate create agent form.
document.body.addEventListener("htmx:afterSettle", () => {
  const createAgentForm = "#createAgentForm";
  if (document.querySelector(createAgentForm)) {
    formValidation(createAgentForm);
  }
});