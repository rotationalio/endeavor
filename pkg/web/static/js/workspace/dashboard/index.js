import { formValidation } from "../../main.js";

// Validate create agent form.
document.body.addEventListener("DOMContentLoaded", () => {
  const createAgentForm = "#createAgentForm";
  if (document.querySelector(createAgentForm)) {
    formValidation(createAgentForm);
  }
});